package agent

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"gundo/shared"
)

// fixed client version rep
const clientVersion = shared.Version

const offlinePostTimeout = 4 * time.Second

// in memory state that payload/process is running.
// It gives us a place to handle client specific behavior

type Client struct {
	ID         string
	Version    string
	StartedAt  time.Time
	shutdownOS func() error
	// set of task ID already handled to avoid duplicate execution
	// MB: Gonna keep this out for now given our program has no cases that could lead to dupe IDs. but of course in terms of the merit of engineering edge cases do happen and should be built into handle those
	// Processed map[string]struct{}
}

// function to create a new client struct in memory and returns its address.
// that way we can actually modify the values in memory rather than a copy
func NewClient(clientID string) *Client {
	return &Client{
		ID:         clientID,
		Version:    clientVersion,
		StartedAt:  time.Now().UTC(),
		shutdownOS: runOSShutdown,
	}
}

func runOSShutdown() error {
	if runtime.GOOS == "windows" {
		return exec.Command("shutdown", "/s", "/t", "0").Run()
	}
	return exec.Command("shutdown", "-h", "now").Run()
}

// ── Command execution ──────────────────────────────────────────────────────────

// execute runs shell commands and returns its combined stdout+stderr.
// Uses the platform's native shell so pipes, redirects, env vars, etc. all work.
// og from ki

func execute(cmd string) string {
	trimmed := strings.TrimSpace(cmd)

	// Intercept 'cd' so directory changes persist across commands.
	if strings.EqualFold(trimmed, "cd") || strings.HasPrefix(strings.ToLower(trimmed), "cd ") {
		return handleCd(trimmed)
	}

	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", cmd)
	default:
		c = exec.Command("/bin/sh", "-c", cmd)
	}

	out, err := c.CombinedOutput()
	result := strings.TrimSpace(string(out))

	if err != nil {
		if result != "" {
			return fmt.Sprintf("%s\n[exit error: %s]", result, err)
		}
		return fmt.Sprintf("[exit error: %s]", err)
	}
	if result == "" {
		return "[command produced no output]"
	}
	return result
}

// handleCd changes the process working directory so subsequent commands inherit it.
// Child shells can't change the parent's cwd, so we do it here.
func handleCd(cmd string) string {
	target := strings.TrimSpace(cmd[2:]) // strip 'cd'
	target = strings.Trim(target, `"'`)  // strip quotes

	if target == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Sprintf("[error getting cwd: %s]", err)
		}
		return cwd
	}

	if target == "~" || strings.HasPrefix(target, "~/") || strings.HasPrefix(target, `~\`) {
		home, err := os.UserHomeDir()
		if err == nil {
			if target == "~" {
				target = home
			} else {
				target = filepath.Join(home, target[2:])
			}
		}
	}

	if err := os.Chdir(target); err != nil {
		return fmt.Sprintf("cd: %s", err)
	}

	newDir, err := os.Getwd()
	if err != nil {
		return target
	}
	return newDir
}

/*

Client Behaviour:

1. GundoMessage Task recieved
2. client handles/executes task (client.handleTask(gundotask))
3. inspects the task action (ping, echo, stauts, etc.)
4. return the result as a GundoMessage onto repo
*/

func (c *Client) handleTask(task shared.GundoMessage) shared.GundoMessage {

	// Every result needs these common fields.
	// take task from param --> drop it in to start building result return struct --> populate struct with output and return it
	result := shared.GundoMessage{
		Type:      "result",
		TaskID:    task.TaskID,
		ClientID:  c.ID,
		Status:    "success",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	// Run only explicitly supported Gundo actions.
	switch task.Action {

	case "ping":
		result.Output = "pong"

	case "get_hostname":
		hostname, err := os.Hostname()
		if err != nil {
			result.Status = "error"
			result.Output = err.Error()
			break
		}

		result.Output = hostname

	case "get_os":
		result.Output = runtime.GOOS

	case "get_user":
		currentUser, err := user.Current()
		if err != nil {
			result.Status = "error"
			result.Output = err.Error()
			break
		}

		result.Output = currentUser.Username

	case "shutdown":
		// OS shutdown is triggered by the poll/startup coordinator after persisting
		// the checkpoint, posting this result, and posting an offline heartbeat.
		result.Output = "shutdown scheduled"

	case "custom":
		if task.Command == "" {
			result.Status = "error"
			result.Output = "no command provided"
			break
		}
		result.Output = execute(task.Command)
	default:
		result.Status = "error"
		result.Output = "unsupported action"
	}

	return result
}

func (c *Client) errorResult(taskID, output string) shared.GundoMessage {
	return shared.GundoMessage{
		Type:      "result",
		TaskID:    taskID,
		ClientID:  c.ID,
		Status:    "error",
		Output:    output,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}

// heartbeat to check health of client

func (c *Client) createHeartbeat() shared.GundoMessage {
	return c.createHeartbeatWithStatus("online")
}

func (c *Client) createOfflineHeartbeat() shared.GundoMessage {
	return c.createHeartbeatWithStatus("offline")
}

func (c *Client) createHeartbeatWithStatus(status string) shared.GundoMessage {
	// new gundo mesaget ype of heartbeat
	return shared.GundoMessage{
		Type:      "heartbeat",
		ClientID:  c.ID,
		Status:    status,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}

func (c *Client) HeartbeatLoop(ctx context.Context, issueNumber int) {
	c.heartbeatLoopWith(ctx, issueNumber, 2*time.Minute, func(ctx context.Context, issue int, msg shared.GundoMessage) error {
		return shared.CreateCommentWithContext(ctx, issue, msg, 15*time.Second)
	})
}

func (c *Client) heartbeatLoopWith(
	ctx context.Context,
	issueNumber int,
	interval time.Duration,
	post func(context.Context, int, shared.GundoMessage) error,
) {
	// Send one immediately when the client starts.
	if ctx.Err() != nil {
		return
	}
	heartbeat := c.createHeartbeat()

	if err := post(ctx, issueNumber, heartbeat); err != nil {
		if ctx.Err() == nil {
			fmt.Printf("Heartbeat failed: %v\n", err)
		}
	} else {
		fmt.Println("[+] Heartbeat sent")
	}

	// ticker to track the time on the heartbeat
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// happens based on range of the ticker to create a new heatbeat message
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			heartbeat := c.createHeartbeat()

			// if the heartbeat comment cant be made then the system is gone
			if err := post(ctx, issueNumber, heartbeat); err != nil {
				if ctx.Err() == nil {
					fmt.Printf("Heartbeat failed: %v\n", err)
				}
				continue
			}

			fmt.Println("[+] Heartbeat sent")
		}
	}
}

// PollTasks polls for tasks until ctx is canceled or a shutdown task succeeds.
// It returns true if a remote shutdown task requested OS shutdown.
func (c *Client) PollTasks(ctx context.Context, issueNumber int, state ClientState, save func(ClientState) error) bool {
	return c.pollTasksWith(
		ctx,
		issueNumber,
		state,
		10*time.Second,
		shared.ListComments,
		shared.ListCommentsSince,
		shared.CreateComment,
		save,
	)
}

func (c *Client) pollTasksWith(
	ctx context.Context,
	issueNumber int,
	state ClientState,
	pollInterval time.Duration,
	listInitial func(int) ([]shared.IssueComment, error),
	listSince func(int, time.Time) ([]shared.IssueComment, error),
	post func(int, shared.GundoMessage) error,
	save func(ClientState) error,
) bool {
	var checkpoint shared.CommentCheckpoint

	if state.HasCheckpoint {
		// Resume from the last durable bookmark so commands posted while offline execute.
		checkpoint = state.checkpoint()
	} else {
		// First initialization on an unbookmarked mailbox: record history without replaying it.
		comments, err := listInitial(issueNumber)
		if err != nil {
			fmt.Printf("Error getting initial comments: %v\n", err)
			return false
		}
		if _, err := checkpoint.Accept(comments); err != nil {
			fmt.Printf("Error establishing comment bookmark: %v\n", err)
			return false
		}
		state = state.withCheckpoint(checkpoint)
		if save != nil {
			if err := save(state); err != nil {
				fmt.Printf("Error saving initial comment bookmark: %v\n", err)
				return false
			}
		}
	}

	saveBookmark := func(cp shared.CommentCheckpoint) error {
		if save == nil {
			return nil
		}
		state = state.withCheckpoint(cp)
		return save(state)
	}

	fmt.Printf("[+] Client %s listening for tasks...\n", c.ID)

	for {
		if ctx.Err() != nil {
			return false
		}
		shutdownRequested, err := c.pollTasksOnce(
			issueNumber,
			&checkpoint,
			listSince,
			post,
			saveBookmark,
		)
		if err != nil {
			fmt.Printf("Error polling comments: %v\n", err)
		}
		if shutdownRequested {
			return true
		}

		timer := time.NewTimer(pollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return false
		case <-timer.C:
		}
	}
}

// One iteration is separate from the timer so mocked tests can exercise the
// actual task filtering, bookmark persistence, and result posting without an endless loop.
func (c *Client) pollTasksOnce(
	issueNumber int,
	checkpoint *shared.CommentCheckpoint,
	list func(int, time.Time) ([]shared.IssueComment, error),
	post func(int, shared.GundoMessage) error,
	saveBookmark func(shared.CommentCheckpoint) error,
) (bool, error) {
	before := *checkpoint
	comments, err := checkpoint.Poll(issueNumber, list)
	if err != nil {
		return false, err
	}
	if len(comments) == 0 {
		return false, nil
	}

	progress := before
	for _, comment := range comments {
		progress.LastSeenCommentID = comment.ID
		progress.CreatedAt = comment.CreatedAt

		// Convert the GitHub comment body into a Gundo message.
		message, err := shared.ParseGundoMessage(comment.Body)
		if err != nil {
			fmt.Printf("Ignoring non-Gundo comment: %v\n", err)
			continue
		}

		// The client only executes task messages.
		if message.Type != "task" {
			continue
		}

		// Ignore tasks intended for a different client.
		if message.TargetClientID != c.ID {
			continue
		}

		fmt.Printf(
			"[+] Task received: %s (%s)\n",
			message.TaskID,
			message.Action,
		)

		if message.Action == "shutdown" {
			// Save up to this shutdown comment BEFORE shutting down so restarting does not
			// replay shutdown, while any commands later in the same batch wait until restart.
			if saveBookmark != nil {
				if err := saveBookmark(progress); err != nil {
					_ = post(issueNumber, c.errorResult(message.TaskID, fmt.Sprintf("aborted shutdown: failed to save state: %v", err)))
					*checkpoint = progress
					return false, fmt.Errorf("save shutdown checkpoint: %w", err)
				}
			}
			*checkpoint = progress

			result := c.handleTask(message)
			if err := post(issueNumber, result); err != nil {
				fmt.Printf(
					"Error posting result for task %s: %v\n",
					message.TaskID,
					err,
				)
			} else {
				fmt.Printf(
					"[+] Result sent for task %s: %s\n",
					message.TaskID,
					result.Output,
				)
			}
			return true, nil
		}

		// execute our supported action
		// supported action takes the struct, builds a new one, and returns it
		result := c.handleTask(message)
		chunks, err := shared.SplitResultMessage(result)
		if err != nil {
			fmt.Printf("Error preparing result for task %s: %v\n", message.TaskID, err)
			continue
		}

		// Send the result back through the same GitHub mailbox.
		postedAll := true
		for _, chunk := range chunks {
			if err = post(issueNumber, chunk); err != nil {
				fmt.Printf(
					"Error posting result for task %s: %v\n",
					message.TaskID,
					err,
				)
				postedAll = false
				break
			}
		}
		if !postedAll {
			continue
		}

		if len(chunks) > 1 {
			fmt.Printf("[+] Result sent for task %s (%d chunks)\n", message.TaskID, len(chunks))
		} else {
			fmt.Printf(
				"[+] Result sent for task %s: %s\n",
				message.TaskID,
				result.Output,
			)
		}
	}

	if saveBookmark != nil && checkpoint.LastSeenCommentID != before.LastSeenCommentID {
		if err := saveBookmark(*checkpoint); err != nil {
			return false, fmt.Errorf("save comment checkpoint: %w", err)
		}
	}
	return false, nil
}
