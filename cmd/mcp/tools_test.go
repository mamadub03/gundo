package main

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Exercise tool discovery, schema validation and handlers through an MCP client.
func TestGundoTools(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	// A real SDK client/server exchange messages in memory. This exercises
	// MCP schemas and handlers without Claude, a network listener, or credentials.
	st, ct := mcp.NewInMemoryTransports()
	ss, err := newServer().Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "scaffold-test", Version: "v1"}, nil)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	tools, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, tool := range tools.Tools {
		names[tool.Name] = true
	}
	for _, name := range []string{"list_agents", "run_action", "greet", "get_time"} {
		if !names[name] {
			t.Fatalf("missing tool %s", name)
		}
	}
	listed, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "list_agents", Arguments: map[string]any{}})
	if err != nil {
		t.Fatal(err)
	}
	var agents ListAgentsOutput
	decodeStructured(t, listed, &agents)
	if !agents.Simulated || len(agents.Agents) != 3 || agents.Agents[0].MailboxNumber != 22 {
		t.Fatalf("unexpected agents: %+v", agents)
	}

	// Each row is a tool call: valid actions must return their expected fixture;
	// invalid arguments and unavailable mailboxes must return tool errors.
	for _, tc := range []struct {
		name      string
		args      map[string]any
		want      string
		wantError bool
	}{
		{"windows hostname", map[string]any{"mailbox_number": 22, "action": "get_hostname"}, "LAB-WIN-22", false},
		{"linux hostname", map[string]any{"mailbox_number": 23, "action": "get_hostname"}, "lab-linux-23", false},
		{"ping", map[string]any{"mailbox_number": 22, "action": "ping"}, "pong", false},
		{"os", map[string]any{"mailbox_number": 23, "action": "get_os"}, "linux", false},
		{"user", map[string]any{"mailbox_number": 23, "action": "get_user"}, "researcher", false},
		{"custom", map[string]any{"mailbox_number": 22, "action": "custom", "command": "echo hello"}, "hello", false},
		{"shutdown fixture", map[string]any{"mailbox_number": 22, "action": "shutdown"}, "simulated shutdown acknowledged; no machine or fixture state was changed", false},
		{"offline", map[string]any{"mailbox_number": 24, "action": "ping"}, "", true},
		{"unknown mailbox", map[string]any{"mailbox_number": 999, "action": "ping"}, "", true},
		{"unknown action", map[string]any{"mailbox_number": 22, "action": "unknown"}, "", true},
		{"missing mailbox", map[string]any{"action": "ping"}, "", true},
		{"unexpected field", map[string]any{"mailbox_number": 22, "action": "ping", "extra": true}, "", true},
		{"missing command", map[string]any{"mailbox_number": 22, "action": "custom"}, "", true},
		{"unknown fixture", map[string]any{"mailbox_number": 22, "action": "custom", "command": "other"}, "", true},
		{"irrelevant command", map[string]any{"mailbox_number": 22, "action": "ping", "command": "hostname"}, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "run_action", Arguments: tc.args})
			if err != nil {
				t.Fatal(err)
			}
			if result.IsError != tc.wantError {
				t.Fatalf("IsError = %v; result: %+v", result.IsError, result)
			}
			if tc.wantError {
				return
			}
			var got RunActionOutput
			decodeStructured(t, result, &got)
			if !got.Simulated || got.TaskID == "" || got.Status != "success" || got.Output != tc.want || got.MailboxNumber != tc.args["mailbox_number"] || got.Action != tc.args["action"] {
				t.Fatalf("unexpected result: %+v", got)
			}
			for _, agent := range agents.Agents {
				if agent.MailboxNumber == got.MailboxNumber && agent.ClientID != got.ClientID {
					t.Fatalf("wrong target identity: %+v", got)
				}
			}
		})
	}
}

func decodeStructured(t *testing.T, result *mcp.CallToolResult, target any) {
	t.Helper()
	if result.IsError {
		t.Fatalf("tool failed: %+v", result)
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		t.Fatal(err)
	}
}
