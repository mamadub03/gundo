// Package controller contains the operator workflow shared by the terminal and MCP.
// It uses the existing Gundo messages and GitHub mailbox transport.
package controller

import (
	"strings"
	"sync"
	"time"

	"gundo/internal/github"
	"gundo/internal/protocol"
)

// Controller owns discovery progress for one interface process. It does not
// share selected-agent state with another running executable.
type Controller struct {
	mu        sync.Mutex
	mailboxes map[int]DiscoveryMailbox
	// ReportDiscoveryError is optional. Presentation belongs to the caller;
	// the shared package never prints on MCP's stdout.
	ReportDiscoveryError func(int, error)
}

func New() *Controller { return &Controller{mailboxes: make(map[int]DiscoveryMailbox)} }

func (c *Controller) ListAgents() ([]ManagedClient, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return DiscoverClients(c.mailboxes, c.ReportDiscoveryError)
}

// RunAction is the submission/wait sequence previously inside runCommandMenu.
// The caller constructs the existing message, retaining its TaskID for display.
// posted lets the terminal report progress after the POST; MCP passes nil.
// No retries or execution changes are introduced here.
func RunAction(client ManagedClient, task protocol.GundoMessage, posted func()) (protocol.GundoMessage, error) {
	created, err := github.CreateCommentWithMetadata(client.IssueNumber, task)
	if err != nil {
		return protocol.GundoMessage{}, err
	}
	if posted != nil {
		posted()
	}
	return WaitForResult(client.IssueNumber, task.TaskID, github.CommentCheckpoint{LastSeenCommentID: created.ID, CreatedAt: created.CreatedAt})
}

// temp: represents the controllers known info about a client
type ManagedClient struct {
	ClientID    string
	IssueNumber int
	LastSeen    time.Time
	Online      bool
}

// Discovery retains only a bookmark and the latest heartbeat per mailbox,
// rather than keeping every historical comment in memory.
type DiscoveryMailbox struct {
	ClientID   string
	Checkpoint github.CommentCheckpoint
	LastSeen   time.Time
}

func DiscoverClients(mailboxes map[int]DiscoveryMailbox, report func(int, error)) ([]ManagedClient, error) {
	// process used to discover available cinets

	// list all the issues representing the clients
	issues, err := github.ListIssues()
	if err != nil {
		return nil, err
	}
	return DiscoverClientsFromIssues(issues, mailboxes, github.ListCommentsSince, report)
}

func DiscoverClientsFromIssues(issues []github.IssueResponse, mailboxes map[int]DiscoveryMailbox,
	list func(int, time.Time) ([]github.IssueComment, error), report func(int, error)) ([]ManagedClient, error) {
	// list representing structs of clients
	var clients []ManagedClient

	// prefixes
	const clientTitlePrefix = "Gundo Client - "

	// represents the treshold to determine an agent offline

	const offlineThreshold = 6 * time.Minute

	for _, issue := range issues {

		// Ignore Issues that do not belong to Gundo clients.
		if !strings.HasPrefix(issue.Title, clientTitlePrefix) {
			continue
		}

		// recieves the client ID that comes after
		clientID := strings.TrimPrefix(
			issue.Title,
			clientTitlePrefix,
		)
		mailbox := mailboxes[issue.Number]
		if mailbox.ClientID != clientID {
			mailbox = DiscoveryMailbox{ClientID: clientID}
		}

		// creating a new managed client for the valid agent issue
		managedClient := ManagedClient{
			ClientID:    clientID,
			IssueNumber: issue.Number,
			LastSeen:    mailbox.LastSeen,
			Online:      false,
		}

		// receive comments to find heartbeat
		comments, err := mailbox.Checkpoint.Poll(issue.Number, list)
		if err != nil {
			if report != nil {
				report(issue.Number, err)
			}

			clients = append(clients, managedClient)
			continue
		}

		// Search newest → oldest because we only care
		// looking for the latest heartbeat.
		for i := len(comments) - 1; i >= 0; i-- {
			message, err := protocol.ParseGundoMessage(comments[i].Body)
			if err != nil {
				continue
			}

			if message.Type != "heartbeat" {
				continue
			}

			if message.ClientID != clientID {
				continue
			}

			heartbeatTime, err := time.Parse(
				time.RFC3339,
				message.Timestamp,
			)
			if err != nil {
				continue
			}

			managedClient.LastSeen = heartbeatTime

			break
		}

		mailbox.LastSeen = managedClient.LastSeen
		mailboxes[issue.Number] = mailbox
		// No new heartbeat means keep the old observation, but recalculate its
		// age on every refresh so an inactive client eventually becomes offline.
		managedClient.Online = !managedClient.LastSeen.IsZero() && time.Since(managedClient.LastSeen) < offlineThreshold

		// adds client to the list of clients structs
		clients = append(clients, managedClient)
	}

	// returns the final list
	return clients, nil
}

// polling comments to poll comments and grab results
// CLI version of pollComments()
func WaitForResult(issueNumber int, taskID string, checkpoint github.CommentCheckpoint) (protocol.GundoMessage, error) {
	return WaitForResultWithPolling(issueNumber, taskID, checkpoint, github.ListCommentsSince, time.Sleep)
}

// Inject the read and sleep operations so tests can run multiple real polling
// iterations without network access or waiting five seconds between them.
func WaitForResultWithPolling(issueNumber int, taskID string, checkpoint github.CommentCheckpoint,
	list func(int, time.Time) ([]github.IssueComment, error), sleep func(time.Duration)) (protocol.GundoMessage, error) {
	for {
		// grab comments
		comments, err := checkpoint.Poll(issueNumber, list)
		if err != nil {
			return protocol.GundoMessage{}, err
		}

		for _, comment := range comments {
			// parses comment into Gundo Struct to read and work with
			message, err := protocol.ParseGundoMessage(comment.Body)
			if err != nil {
				continue
			}

			// We only care about result messages.
			if message.Type != "result" {
				continue
			}

			// We only want the result belonging to
			// the task the controller just sent.
			if message.TaskID != taskID {
				continue
			}

			return message, nil
		}

		sleep(5 * time.Second)
	}
}
