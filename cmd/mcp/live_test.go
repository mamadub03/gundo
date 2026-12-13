package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"gundo/internal/controller"
	"gundo/internal/github"
	"gundo/internal/protocol"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/zalando/go-keyring"
)

type liveTestTransport func(*http.Request) (*http.Response, error)

func (f liveTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// All HTTP and credential storage here are in memory. The live backend and
// shared controller still perform their real discovery/POST/result workflow.
func TestLiveTools(t *testing.T) {
	keyring.MockInit()
	if err := keyring.Set("gundo", "github:webbuilder201/gund-repo", "fake-lab-token"); err != nil {
		t.Fatal(err)
	}
	if err := github.LoadGitHubToken(); err != nil {
		t.Fatal(err)
	}
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	stamp := time.Now().UTC().Truncate(time.Second)
	var task protocol.GundoMessage
	posts, requests := 0, 0
	postStatus, postBody := 201, ""
	resultStatus, actionStatus := 200, "success"
	readHeartbeatFailure := false
	http.DefaultTransport = liveTestTransport(func(req *http.Request) (*http.Response, error) {
		requests++
		if req.URL.Host != "api.github.com" || req.Header.Get("Authorization") != "Bearer fake-lab-token" {
			t.Fatalf("unexpected destination or credential: %s", req.URL.Host)
		}
		respond := func(status int, value any) (*http.Response, error) {
			data, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(string(data)))}, nil
		}
		if req.Method == "GET" && strings.HasSuffix(req.URL.Path, "/issues") {
			return respond(200, []github.IssueResponse{
				{Number: 22, Title: "Gundo Client - client-22"},
				{Number: 24, Title: "Gundo Client - client-24"},
				{Number: 99, Title: "Unrelated issue"},
			})
		}
		if req.Method == "POST" && strings.HasSuffix(req.URL.Path, "/issues/22/comments") {
			posts++
			var envelope github.CommentRequest
			if err := json.NewDecoder(req.Body).Decode(&envelope); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(envelope.Body), &task); err != nil {
				t.Fatal(err)
			}
			if task.Type != "task" || task.TargetClientID != "client-22" || task.TaskID == "" || task.Timestamp == "" {
				t.Fatalf("wire message changed: %+v", task)
			}
			if postStatus != 201 {
				return respond(postStatus, map[string]string{"message": "post denied"})
			}
			if postBody != "" {
				return &http.Response{StatusCode: 201, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(postBody))}, nil
			}
			return respond(201, github.IssueComment{ID: 100, CreatedAt: stamp})
		}
		if req.Method == "GET" && strings.HasSuffix(req.URL.Path, "/issues/24/comments") {
			return respond(200, []github.IssueComment{})
		}
		if req.Method == "GET" && strings.HasSuffix(req.URL.Path, "/issues/22/comments") {
			// Discovery starts unfiltered, then uses the heartbeat checkpoint.
			if req.URL.Query().Get("since") == stamp.Add(-time.Second).Format(time.RFC3339) && task.TaskID != "" {
				if resultStatus != 200 {
					return respond(resultStatus, map[string]string{"message": "result read failed"})
				}
				result := protocol.GundoMessage{Type: "result", TaskID: task.TaskID, ClientID: "client-22", Status: actionStatus, Output: "recorded lab output"}
				body, _ := json.Marshal(result)
				return respond(200, []github.IssueComment{
					{ID: 99, CreatedAt: stamp, Body: `{"type":"result","task_id":"old","output":"wrong result"}`},
					{ID: 101, CreatedAt: stamp, Body: string(body)},
				})
			}
			if readHeartbeatFailure {
				return respond(503, map[string]string{"message": "heartbeat unavailable"})
			}
			heartbeat := protocol.GundoMessage{Type: "heartbeat", ClientID: "client-22", Timestamp: stamp.Add(-time.Minute).Format(time.RFC3339)}
			body, _ := json.Marshal(heartbeat)
			return respond(200, []github.IssueComment{{ID: 10, CreatedAt: stamp.Add(-time.Minute), Body: string(body)}})
		}
		t.Fatalf("unexpected HTTP call: %s %s", req.Method, req.URL)
		return nil, fmt.Errorf("unexpected request")
	})
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	st, ct := mcp.NewInMemoryTransports()
	server := newServerWithBackend(&liveBackend{operations: controller.New()})
	ss, err := server.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "live-test", Version: "1"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	call := func(name string, args map[string]any) *mcp.CallToolResult {
		t.Helper()
		result, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	listed := call("list_agents", map[string]any{})
	var agents ListAgentsOutput
	decodeStructured(t, listed, &agents)
	if agents.Simulated || len(agents.Agents) != 2 || !agents.Agents[0].Online || agents.Agents[1].Online || agents.Agents[0].OS != "" {
		t.Fatalf("incorrect live discovery: %+v", agents)
	}
	for _, action := range []string{"ping", "get_hostname", "get_os", "get_user", "custom", "shutdown"} {
		args := map[string]any{"mailbox_number": 22, "action": action}
		if action == "custom" {
			args["command"] = "ls /tmp"
		}
		result := call("run_action", args)
		var got RunActionOutput
		decodeStructured(t, result, &got)
		if got.Simulated || got.MailboxNumber != 22 || got.ClientID != "client-22" || got.TaskID != task.TaskID || got.Output != "recorded lab output" || task.Action != action {
			t.Fatalf("wrong live result: %+v, task %+v", got, task)
		}
		if action == "custom" && task.Command != "ls /tmp" {
			t.Fatal("custom command was not forwarded unchanged")
		}
	}
	if posts != 6 {
		t.Fatalf("expected one POST per action, got %d", posts)
	}
	before := posts
	for _, args := range []map[string]any{
		{"mailbox_number": 24, "action": "ping"},
		{"mailbox_number": 99, "action": "ping"},
		{"mailbox_number": 22, "action": "custom"},
		{"mailbox_number": 22, "action": "ping", "command": "hostname"},
	} {
		if !call("run_action", args).IsError {
			t.Fatalf("expected error for %+v", args)
		}
	}
	if posts != before {
		t.Fatal("invalid request submitted a task")
	}
	readHeartbeatFailure = true
	if !call("run_action", map[string]any{"mailbox_number": 22, "action": "ping"}).IsError || posts != before {
		t.Fatal("failed heartbeat read must not submit")
	}
	readHeartbeatFailure = false
	for _, scenario := range []string{"post denied", "post response malformed", "result read failure", "agent action failure"} {
		t.Run(scenario, func(t *testing.T) {
			postStatus, postBody, resultStatus, actionStatus = 201, "", 200, "success"
			switch scenario {
			case "post denied":
				postStatus = 403
			case "post response malformed":
				postBody = "broken"
			case "result read failure":
				resultStatus = 503
			case "agent action failure":
				actionStatus = "error"
			}
			before := posts
			result := call("run_action", map[string]any{"mailbox_number": 22, "action": "ping"})
			if !result.IsError || posts != before+1 {
				t.Fatalf("failure hidden or POST retried: %+v, posts %d", result, posts-before)
			}
			if scenario == "agent action failure" {
				var got RunActionOutput
				data, _ := json.Marshal(result.StructuredContent)
				if err := json.Unmarshal(data, &got); err != nil {
					t.Fatal(err)
				}
				if got.Status != "error" || got.TaskID != task.TaskID || got.Output != "recorded lab output" {
					t.Fatalf("lost action error details: %+v", got)
				}
			} else {
				data, err := json.Marshal(result.Content)
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(data), task.TaskID) || !strings.Contains(string(data), "do not automatically resubmit") {
					t.Fatalf("failure lost task correlation or delivery uncertainty: %s", data)
				}
			}
		})
	}
	// Cancellation before an operation must not submit a task or read GitHub.
	cancelled, stop := context.WithCancel(ctx)
	stop()
	beforeRequests := requests
	if _, err := (&liveBackend{operations: controller.New()}).RunAction(cancelled, RunActionInput{MailboxNumber: 22, Action: "ping"}); err == nil || requests != beforeRequests {
		t.Fatal("cancelled request reached GitHub")
	}
}
