// Package controller implements the operator role and GitHub mailbox discovery.
package controller

import (
	"fmt"
	"strings"
	"time"

	"gundo/shared"
)

// temp: represents the controllers known info about a client
type ManagedClient struct {
	ClientID    string
	IssueNumber int
	LastSeen    time.Time
	Online      bool
}

// Discovery retains only a bookmark, offline state, and the latest heartbeat per
// mailbox, rather than keeping every historical comment in memory.
type discoveryMailbox struct {
	ClientID   string
	Checkpoint shared.CommentCheckpoint
	LastSeen   time.Time
	Offline    bool
}

func discoverClients(mailboxes map[int]discoveryMailbox) ([]ManagedClient, error) {
	// process used to discover available cinets

	// list all the issues representing the clients
	issues, err := shared.ListIssues()
	if err != nil {
		return nil, err
	}
	return discoverClientsFromIssues(issues, mailboxes, shared.ListCommentsSince)
}

func discoverClientsFromIssues(issues []shared.IssueResponse, mailboxes map[int]discoveryMailbox,
	list func(int, time.Time) ([]shared.IssueComment, error)) ([]ManagedClient, error) {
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
			mailbox = discoveryMailbox{ClientID: clientID}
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
			fmt.Printf(
				"Could not read Issue #%d: %s\n",
				issue.Number,
				consoleLabel(err.Error()),
			)

			clients = append(clients, managedClient)
			continue
		}

		// Search newest → oldest because we only care
		// looking for the latest heartbeat.
		for i := len(comments) - 1; i >= 0; i-- {
			message, err := shared.ParseGundoMessage(comments[i].Body)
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
			mailbox.Offline = message.Status == "offline"

			break
		}

		mailbox.LastSeen = managedClient.LastSeen
		mailboxes[issue.Number] = mailbox
		// An explicit offline heartbeat marks the agent offline immediately;
		// otherwise keep the old observation and recalculate age on every refresh.
		managedClient.Online = !mailbox.Offline && !managedClient.LastSeen.IsZero() && time.Since(managedClient.LastSeen) < offlineThreshold

		// adds client to the list of clients structs
		clients = append(clients, managedClient)
	}

	// returns the final list
	return clients, nil
}

// polling comments to poll comments and grab results
// CLI version of pollComments()
func waitForResult(issueNumber int, taskID string, checkpoint shared.CommentCheckpoint) (shared.GundoMessage, error) {
	return waitForResultWithPolling(issueNumber, taskID, checkpoint, shared.ListCommentsSince, time.Sleep)
}

// Inject the read and sleep operations so tests can run multiple real polling
// iterations without network access or waiting five seconds between them.
func waitForResultWithPolling(issueNumber int, taskID string, checkpoint shared.CommentCheckpoint,
	list func(int, time.Time) ([]shared.IssueComment, error), sleep func(time.Duration)) (shared.GundoMessage, error) {
	chunks := make(map[int]shared.GundoMessage)
	expectedTotal := 0
	var base shared.GundoMessage

	for {
		// grab comments
		comments, err := checkpoint.Poll(issueNumber, list)
		if err != nil {
			return shared.GundoMessage{}, err
		}

		for _, comment := range comments {
			// parses comment into Gundo Struct to read and work with
			message, err := shared.ParseGundoMessage(comment.Body)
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

			if message.TotalChunks <= 1 {
				return message, nil
			}
			if message.ChunkIndex < 1 || message.ChunkIndex > message.TotalChunks {
				continue
			}
			if expectedTotal == 0 {
				expectedTotal = message.TotalChunks
				base = message
			} else if message.TotalChunks != expectedTotal {
				continue
			}
			chunks[message.ChunkIndex] = message
			if len(chunks) == expectedTotal {
				parts := make([]string, expectedTotal)
				for i := 1; i <= expectedTotal; i++ {
					parts[i-1] = chunks[i].Output
				}
				base.Output = shared.JoinChunkOutputs(parts)
				base.ChunkIndex = 0
				base.TotalChunks = 0
				return base, nil
			}
		}

		sleep(5 * time.Second)
	}
}

// The menu selects existing actions; transport and result correlation stay shared.
func runCommandMenu(console *operatorConsole, client ManagedClient) string {
	return runCommandMenuWith(
		console,
		client,
		shared.CreateCommentWithMetadata,
		shared.ListCommentsSince,
		time.Sleep,
	)
}

func runCommandMenuWith(
	console *operatorConsole,
	client ManagedClient,
	post func(int, shared.GundoMessage) (shared.IssueComment, error),
	list func(int, time.Time) ([]shared.IssueComment, error),
	sleep func(time.Duration),
) string {
	labels := []string{"Ping", "Get hostname", "Get operating system", "Get current user", "Custom command…", "Shutdown…", "Back to agents"}
	actions := []string{"ping", "get_hostname", "get_os", "get_user", "custom", "shutdown"}
	// Clear only when entering the agent; retain its action/result transcript.
	console.screen()
	console.agentHeading(client)
	for {
		choice, err := console.selectItem("Select an action", labels)
		if err != nil || choice == len(actions) {
			return ""
		}
		action := actions[choice]
		command := ""
		if action == "custom" {
			command, err = console.line("  Command (empty to cancel): ")
			if err != nil {
				return ""
			}
			if command == "" {
				continue
			}
		}
		if action == "shutdown" {
			answer, err := console.line(fmt.Sprintf("  Shut down agent on Issue #%d? Type yes: ", client.IssueNumber))
			if err != nil {
				return ""
			}
			if answer != "yes" {
				continue
			}
		}
		task := shared.CreateTaskMessage(action)
		task.TargetClientID = client.ClientID
		task.Command = command
		started := time.Now()
		fmt.Fprintf(console.out, "\n  Sending %s · Issue #%d\n", labels[choice], client.IssueNumber)
		if command != "" {
			fmt.Fprintf(console.out, "  Command  %s\n", consoleLabel(command))
		}
		fmt.Fprintf(console.out, "  Task     %s\n", task.TaskID)
		createdTask, err := post(client.IssueNumber, task)
		if err != nil {
			console.failure(err)
			continue
		}
		fmt.Fprintln(console.out, console.style("33", "  Task posted. Waiting for result…"))
		result, err := waitForResultWithPolling(
			client.IssueNumber,
			task.TaskID,
			shared.CommentCheckpoint{LastSeenCommentID: createdTask.ID, CreatedAt: createdTask.CreatedAt},
			list,
			sleep,
		)
		if err != nil {
			console.failure(err)
			continue
		}
		console.result(labels[choice], task.TaskID, result, time.Since(started))
		if action == "shutdown" && result.Status == "success" {
			return fmt.Sprintf("Shutdown requested for Agent #%d (%s).", client.IssueNumber, consoleLabel(result.Output))
		}
	}
}

// DiscoverAgents exposes existing mailbox discovery to non-console frontends.
func DiscoverAgents() ([]ManagedClient, error) {
	return discoverClients(make(map[int]discoveryMailbox))
}

// RunAction submits an action to an agent and waits for the correlated result.
func RunAction(client ManagedClient, action, command string) (shared.GundoMessage, string, error) {
	task := shared.CreateTaskMessage(action)
	task.TargetClientID = client.ClientID
	task.Command = command

	createdTask, err := shared.CreateCommentWithMetadata(client.IssueNumber, task)
	if err != nil {
		return shared.GundoMessage{}, task.TaskID, err
	}

	result, err := waitForResult(
		client.IssueNumber,
		task.TaskID,
		shared.CommentCheckpoint{LastSeenCommentID: createdTask.ID, CreatedAt: createdTask.CreatedAt},
	)
	if err != nil {
		return shared.GundoMessage{}, task.TaskID, err
	}
	return result, task.TaskID, nil
}

func Run() {
	console := newOperatorConsole()
	mailboxes := make(map[int]discoveryMailbox)
	showOffline := true
	notice := ""
	for {
		console.screen()
		fmt.Fprintln(console.out, "\n  Discovering agents…")
		clients, err := discoverClients(mailboxes)
		if err != nil {
			console.failure(err)
			choice, selectErr := console.selectItem("Discovery failed", []string{"Retry discovery", "Quit"})
			if selectErr != nil || choice == 1 {
				return
			}
			continue
		}
		// Toggling visibility uses this snapshot and does not spend another API request.
		firstView := true
		for {
			if !firstView {
				console.screen()
			}
			firstView = false
			online := 0
			for _, client := range clients {
				if client.Online {
					online++
				}
			}
			fmt.Fprintf(console.out, "\n  AGENTS  ·  %s  ·  %s\n", console.style("32", fmt.Sprintf("%d online", online)), console.style("32", fmt.Sprintf("%d offline", len(clients)-online)))
			if notice != "" {
				fmt.Fprintln(console.out, "  "+notice)
				notice = ""
			}
			visible := visibleAgents(clients, showOffline)
			if len(visible) == 0 {
				fmt.Fprintln(console.out, "  No agents in this view. Refresh or show offline agents.")
			}
			labels := console.agentLabels(visible)
			toggle := "Show offline agents"
			if showOffline {
				toggle = "Hide offline agents"
			}
			labels = append(labels, "Refresh agents", toggle, "Quit")
			choice, err := console.selectItem("Select an agent", labels)
			if err != nil || choice == len(visible)+2 {
				return
			}
			if choice == len(visible)+1 {
				showOffline = !showOffline
				continue
			}
			if choice == len(visible) {
				break
			}
			selected := visible[choice]
			if !selected.Online {
				notice = "This agent is offline. Refresh after it starts sending heartbeats."
				continue
			}
			notice = runCommandMenu(console, selected)
			break
		}
	}
}
