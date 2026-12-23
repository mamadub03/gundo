// Package agent implements the client role and local GitHub mailbox lifecycle.
package agent

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
	"uuid"

	"gundo/shared"
)

func Run() {
	var state ClientState

	savedState, err := loadState()

	if err == nil {
		state = savedState

		fmt.Printf("[+] Loaded existing client\n")
		fmt.Printf("[+] Client ID: %s\n", state.ClientID)
		fmt.Printf("[+] Mailbox: Issue #%d\n", state.IssueNumber)

	} else if os.IsNotExist(err) {

		fmt.Println("[+] First run detected")

		clientID := uuid.New().String()

		issue := shared.IssueRequest{
			Title: "Gundo Client - " + clientID,
			Body:  "Gundo client mailbox",
		}

		createdIssue, err := shared.CreateIssue(issue)
		if err != nil {
			fmt.Printf("Failed to create mailbox: %v\n", err)
			return
		}

		state = ClientState{
			ClientID:      clientID,
			IssueNumber:   createdIssue.Number,
			HasCheckpoint: true,
		}

		if err := saveState(state); err != nil {
			fmt.Printf("Failed to save client state: %v\n", err)
			return
		}

		fmt.Printf("[+] Created Client ID: %s\n", state.ClientID)
		fmt.Printf("[+] Created mailbox: Issue #%d\n", state.IssueNumber)

	} else {
		fmt.Printf("Failed to load state: %v\n", err)
		return
	}

	// Listen for Ctrl+C and OS shutdown/close signals (including Windows CTRL_SHUTDOWN_EVENT).
	sigCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	client := NewClient(state.ClientID)
	runAgentSession(
		sigCtx,
		stopSignals,
		client,
		state,
		2*time.Minute,
		10*time.Second,
		saveState,
		shared.ListComments,
		shared.ListCommentsSince,
		shared.CreateComment,
		func(ctx context.Context, issue int, msg shared.GundoMessage) error {
			return shared.CreateCommentWithContext(ctx, issue, msg, 15*time.Second)
		},
		func(issue int, msg shared.GundoMessage) error {
			return shared.CreateCommentWithContext(context.Background(), issue, msg, offlinePostTimeout)
		},
	)
}

func runAgentSession(
	sigCtx context.Context,
	stopSignals func(),
	client *Client,
	state ClientState,
	heartbeatInterval time.Duration,
	pollInterval time.Duration,
	save func(ClientState) error,
	listInitial func(int) ([]shared.IssueComment, error),
	listSince func(int, time.Time) ([]shared.IssueComment, error),
	post func(int, shared.GundoMessage) error,
	postHeartbeat func(context.Context, int, shared.GundoMessage) error,
	postOffline func(int, shared.GundoMessage) error,
) {
	runCtx, cancelRun := context.WithCancel(sigCtx)
	defer cancelRun()

	var hbWG sync.WaitGroup
	hbWG.Add(1)
	go func() {
		defer hbWG.Done()
		client.heartbeatLoopWith(runCtx, state.IssueNumber, heartbeatInterval, postHeartbeat)
	}()

	pollDone := make(chan bool, 1)
	go func() {
		pollDone <- client.pollTasksWith(
			runCtx,
			state.IssueNumber,
			state,
			pollInterval,
			listInitial,
			listSince,
			post,
			save,
		)
	}()

	var shutdownRequested bool
	select {
	case shutdownRequested = <-pollDone:
		cancelRun()
	case <-sigCtx.Done():
		cancelRun()
	}

	// Wait for any in-flight online heartbeat to finish/cancel before sending offline,
	// preventing an older online heartbeat from landing after the offline notification.
	hbWG.Wait()
	if stopSignals != nil {
		stopSignals()
	}

	if err := postOffline(state.IssueNumber, client.createOfflineHeartbeat()); err != nil {
		fmt.Printf("Failed to send offline status: %v\n", err)
	} else {
		fmt.Println("[+] Offline status sent")
	}

	if shutdownRequested && client.shutdownOS != nil {
		if err := client.shutdownOS(); err != nil {
			fmt.Printf("OS shutdown command failed: %v\n", err)
		}
	}
}
