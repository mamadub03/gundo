package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"gundo/controller"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type EmptyInput struct{}

type RunActionInput struct {
	MailboxNumber int    `json:"mailbox_number"`
	Action        string `json:"action"`
	Command       string `json:"command,omitempty"`
}

type AgentSummary struct {
	MailboxNumber int    `json:"mailbox_number"`
	ClientID      string `json:"client_id"`
	Label         string `json:"label"`
	Online        bool   `json:"online"`
}

type ListAgentsOutput struct {
	Agents []AgentSummary `json:"agents"`
}

type RunActionOutput struct {
	MailboxNumber int    `json:"mailbox_number"`
	ClientID      string `json:"client_id"`
	TaskID        string `json:"task_id"`
	Action        string `json:"action"`
	Status        string `json:"status"`
	Output        string `json:"output"`
}

func registerGundoTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_agents",
		Description: "Discover live Gundo agents and heartbeat-based online status.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input EmptyInput) (*mcp.CallToolResult, ListAgentsOutput, error) {
		if err := ctx.Err(); err != nil {
			return nil, ListAgentsOutput{}, err
		}
		agents, err := controller.DiscoverAgents()
		if err != nil {
			return nil, ListAgentsOutput{}, err
		}
		output := ListAgentsOutput{Agents: make([]AgentSummary, 0, len(agents))}
		for _, agent := range agents {
			output.Agents = append(output.Agents, AgentSummary{
				MailboxNumber: agent.IssueNumber,
				ClientID:      agent.ClientID,
				Label:         fmt.Sprintf("Agent #%d", agent.IssueNumber),
				Online:        agent.Online,
			})
		}
		return nil, output, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "run_action",
		Description: "Submit an action to a live Gundo agent and wait for its result.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"mailbox_number": map[string]any{"type": "integer", "minimum": 1},
				"action":         map[string]any{"type": "string", "enum": []string{"ping", "get_hostname", "get_os", "get_user", "custom", "shutdown"}},
				"command":        map[string]any{"type": "string"},
			},
			"required":             []string{"mailbox_number", "action"},
			"additionalProperties": false,
		},
	}, func(ctx context.Context, req *mcp.CallToolRequest, input RunActionInput) (*mcp.CallToolResult, RunActionOutput, error) {
		if err := ctx.Err(); err != nil {
			return nil, RunActionOutput{}, err
		}
		if input.MailboxNumber <= 0 {
			return nil, RunActionOutput{}, fmt.Errorf("mailbox_number must be positive")
		}
		switch input.Action {
		case "ping", "get_hostname", "get_os", "get_user", "custom", "shutdown":
		default:
			return nil, RunActionOutput{}, fmt.Errorf("unsupported action %q", input.Action)
		}
		if input.Action == "custom" && strings.TrimSpace(input.Command) == "" {
			return nil, RunActionOutput{}, fmt.Errorf("command is required for custom")
		}
		if input.Action != "custom" && input.Command != "" {
			return nil, RunActionOutput{}, fmt.Errorf("command is only accepted for custom")
		}

		agents, err := controller.DiscoverAgents()
		if err != nil {
			return nil, RunActionOutput{}, err
		}
		var target *controller.ManagedClient
		for i := range agents {
			if agents[i].IssueNumber == input.MailboxNumber {
				target = &agents[i]
				break
			}
		}
		if target == nil {
			return nil, RunActionOutput{}, fmt.Errorf("unknown Gundo mailbox %d", input.MailboxNumber)
		}
		if !target.Online {
			return nil, RunActionOutput{}, fmt.Errorf("mailbox %d is offline", input.MailboxNumber)
		}

		result, taskID, err := controller.RunAction(*target, input.Action, input.Command)
		output := RunActionOutput{
			MailboxNumber: target.IssueNumber,
			ClientID:      target.ClientID,
			TaskID:        taskID,
			Action:        input.Action,
			Status:        result.Status,
			Output:        result.Output,
		}
		if err != nil {
			return nil, output, fmt.Errorf("task %s on mailbox %d: %w", taskID, target.IssueNumber, err)
		}
		if result.Status != "success" {
			data, marshalErr := json.Marshal(output)
			if marshalErr != nil {
				return nil, output, marshalErr
			}
			return &mcp.CallToolResult{
				IsError:           true,
				StructuredContent: output,
				Content:           []mcp.Content{&mcp.TextContent{Text: string(data)}},
			}, output, nil
		}
		return nil, output, nil
	})
}
