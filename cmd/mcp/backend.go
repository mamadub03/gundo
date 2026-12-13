package main

import (
	"context"
	"fmt"
	"strings"

	"gundo/internal/controller"
	"gundo/internal/protocol"
)

// actionBackend lets the same two tool handlers use fixtures or the shared
// controller. It does not change the messages sent between controller/client.
type actionBackend interface {
	Simulated() bool
	ListAgents(context.Context) (ListAgentsOutput, error)
	RunAction(context.Context, RunActionInput) (RunActionOutput, error)
}

type simulationBackend struct{}

func (simulationBackend) Simulated() bool { return true }

func (simulationBackend) ListAgents(ctx context.Context) (ListAgentsOutput, error) {
	if err := ctx.Err(); err != nil {
		return ListAgentsOutput{}, err
	}
	return ListAgentsOutput{Simulated: true, Agents: simulatedAgents()}, nil
}

func (simulationBackend) RunAction(ctx context.Context, input RunActionInput) (RunActionOutput, error) {
	return simulateAction(ctx, input)
}

type liveBackend struct{ operations *controller.Controller }

func (*liveBackend) Simulated() bool { return false }

func (b *liveBackend) ListAgents(ctx context.Context) (ListAgentsOutput, error) {
	if err := ctx.Err(); err != nil {
		return ListAgentsOutput{}, err
	}
	agents, err := b.operations.ListAgents()
	if err != nil {
		return ListAgentsOutput{}, err
	}
	output := ListAgentsOutput{Agents: make([]AgentSummary, 0, len(agents))}
	for _, agent := range agents {
		// Current discovery has no hostname/OS fields. Do not invent them or
		// silently dispatch extra tasks just to populate list output.
		output.Agents = append(output.Agents, AgentSummary{
			MailboxNumber: agent.IssueNumber, ClientID: agent.ClientID,
			Label: fmt.Sprintf("Agent #%d", agent.IssueNumber), Online: agent.Online,
		})
	}
	return output, nil
}

func (b *liveBackend) RunAction(ctx context.Context, input RunActionInput) (RunActionOutput, error) {
	if err := ctx.Err(); err != nil {
		return RunActionOutput{}, err
	}
	if input.MailboxNumber <= 0 {
		return RunActionOutput{}, fmt.Errorf("mailbox_number must be positive")
	}
	switch input.Action {
	case "ping", "get_hostname", "get_os", "get_user", "custom", "shutdown":
	default:
		return RunActionOutput{}, fmt.Errorf("unsupported action %q", input.Action)
	}
	if input.Action == "custom" && strings.TrimSpace(input.Command) == "" {
		return RunActionOutput{}, fmt.Errorf("command is required for custom")
	}
	if input.Action != "custom" && input.Command != "" {
		return RunActionOutput{}, fmt.Errorf("command is only accepted for custom")
	}
	agents, err := b.operations.ListAgents()
	if err != nil {
		return RunActionOutput{}, err
	}
	var target controller.ManagedClient
	for _, agent := range agents {
		if agent.IssueNumber == input.MailboxNumber {
			target = agent
			break
		}
	}
	if target.ClientID == "" {
		return RunActionOutput{}, fmt.Errorf("unknown Gundo mailbox %d; call list_agents", input.MailboxNumber)
	}
	if !target.Online {
		return RunActionOutput{}, fmt.Errorf("mailbox %d is offline or its heartbeat could not be read", input.MailboxNumber)
	}
	if err := ctx.Err(); err != nil {
		return RunActionOutput{}, err
	}
	// The existing wire model and submission/wait behavior are shared with
	// runCommandMenu. Custom commands are forwarded unchanged to the agent.
	task := protocol.CreateTaskMessage(input.Action)
	task.TargetClientID = target.ClientID
	task.Command = input.Command
	result, err := controller.RunAction(target, task, nil)
	if err != nil {
		return RunActionOutput{}, fmt.Errorf("task %s on mailbox %d: %w; task may have been posted, do not automatically resubmit", task.TaskID, target.IssueNumber, err)
	}
	return RunActionOutput{
		MailboxNumber: target.IssueNumber, ClientID: target.ClientID,
		TaskID: task.TaskID, Action: input.Action, Status: result.Status, Output: result.Output,
	}, nil
}
