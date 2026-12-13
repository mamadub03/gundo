package main

import (
	"context"
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// RunActionInput is the JSON argument object Claude sends to run_action.
// The json tags define the field names visible to Claude. omitempty makes
// command optional; both backends require it when action is "custom".
// Claude targets a mailbox number; the backend resolves its client identity.
type RunActionInput struct {
	MailboxNumber int    `json:"mailbox_number"`
	Action        string `json:"action"`
	Command       string `json:"command,omitempty"`
}

// AgentSummary gives Claude enough information to choose a mailbox.
// ClientID is the underlying identity; MailboxNumber is the operator-facing ID.
type AgentSummary struct {
	MailboxNumber int    `json:"mailbox_number"`
	ClientID      string `json:"client_id"`
	Label         string `json:"label"`
	OS            string `json:"os"`
	Online        bool   `json:"online"`
}

// ListAgentsOutput becomes structured tool output. Simulated explicitly marks
// these agents as fixtures rather than observations from a live environment.
type ListAgentsOutput struct {
	Simulated bool           `json:"simulated"`
	Agents    []AgentSummary `json:"agents"`
}

// RunActionOutput identifies the target, the task, and the returned result.
// TaskID correlates the request and result. Live task/result messages remain
// in GitHub; no separate result-retrieval tool is exposed in this increment.
type RunActionOutput struct {
	Simulated     bool   `json:"simulated"`
	MailboxNumber int    `json:"mailbox_number"`
	ClientID      string `json:"client_id"`
	TaskID        string `json:"task_id"`
	Action        string `json:"action"`
	Status        string `json:"status"`
	Output        string `json:"output"`
}

// registerGundoTools exposes Go functions as discoverable MCP tools.
// AddTool connects a name/description/schema to a handler. The SDK decodes the
// incoming JSON into the handler's input struct and encodes its output struct.
func registerGundoTools(server *mcp.Server, backend actionBackend) {
	listDescription := "List simulated Gundo agents, mailbox numbers and online status. Use these mailbox numbers in run_action. No live agents are contacted."
	actionDescription := "Return a predefined simulated result for an online Gundo mailbox. Supports diagnostics, custom command fixtures, and a shutdown fixture. Never executes commands or shuts down a machine. Results are simulated, not live observations."
	commandDescription := "For custom only: hostname, whoami, or echo hello"
	if !backend.Simulated() {
		listDescription = "Discover live Gundo agents through GitHub. Returns mailbox numbers, client IDs and heartbeat-based online status. Use mailbox_number in run_action. OS and hostname are not supplied by current heartbeats; query the diagnostic actions if needed."
		actionDescription = "Submit an action to a live Gundo agent's GitHub mailbox and wait for its result. Commands execute on the selected agent, not this MCP server. Supports ping, get_hostname, get_os, get_user, custom shell commands, and shutdown. Shutdown powers off the target. Never retry a failed call automatically: its task may already have been posted."
		commandDescription = "Required for custom only: command to execute on the selected agent using its native shell. Use get_os if the target OS is unknown."
	}
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_agents",
		Description: listDescription,
	}, func(ctx context.Context, req *mcp.CallToolRequest, input EmptyInput) (*mcp.CallToolResult, ListAgentsOutput, error) {
		// No arguments are needed: return the fixture list as structured output.
		// A nil CallToolResult lets the SDK build the response from our struct.
		output, err := backend.ListAgents(ctx)
		return nil, output, err
	})
	mcp.AddTool(server, &mcp.Tool{
		Name:        "run_action",
		Description: actionDescription,
		// This explicit schema tells Claude which actions and fields are valid.
		// The SDK checks it before calling the handler. Conditional rules, such
		// as requiring a command for "custom", are checked by the backend.
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"mailbox_number": map[string]any{"type": "integer", "minimum": 1, "description": "Mailbox number returned by list_agents"},
				"action":         map[string]any{"type": "string", "enum": []string{"ping", "get_hostname", "get_os", "get_user", "custom", "shutdown"}},
				"command":        map[string]any{"type": "string", "description": commandDescription},
			},
			"required":             []string{"mailbox_number", "action"},
			"additionalProperties": false,
		},
	}, func(ctx context.Context, req *mcp.CallToolRequest, input RunActionInput) (*mcp.CallToolResult, RunActionOutput, error) {
		// Keep protocol handling here; the selected backend owns action behavior.
		// Returning an error makes the SDK report a failed tool call to Claude.
		output, err := backend.RunAction(ctx, input)
		if err == nil && output.Status != "success" {
			// Keep agent-reported failures visible as MCP tool failures, while
			// retaining the structured task ID, target and output.
			data, marshalErr := json.Marshal(output)
			if marshalErr != nil {
				return nil, output, marshalErr
			}
			return &mcp.CallToolResult{
				IsError: true, StructuredContent: output,
				Content: []mcp.Content{&mcp.TextContent{Text: string(data)}},
			}, output, nil
		}
		return nil, output, err
	})
}
