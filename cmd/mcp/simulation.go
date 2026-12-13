package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"
)

// Fixture data only. No GitHub, credential access, or live agent information.
// Each call returns a fresh slice; there is no global selected-agent state.
func simulatedAgents() []AgentSummary {
	return []AgentSummary{
		{22, "sim-windows-22", "Windows lab", "windows", true},
		{23, "sim-linux-23", "Linux lab", "linux", true},
		{24, "sim-offline-24", "Offline lab", "windows", false},
	}
}

// Future connection point for Gundo's discovery, submission and result waiting.
// This scaffold returns fixtures immediately; it has no task queue or execution.
func simulateAction(ctx context.Context, input RunActionInput) (RunActionOutput, error) {
	// Stop if the request has already been cancelled or its deadline expired.
	if err := ctx.Err(); err != nil {
		return RunActionOutput{}, err
	}
	// Resolve the operator's mailbox number into the fixture's client identity.
	// In live Gundo, the task must carry that identity as TargetClientID.
	var agent AgentSummary
	for _, candidate := range simulatedAgents() {
		if candidate.MailboxNumber == input.MailboxNumber {
			agent = candidate
			break
		}
	}
	// A valid mailbox must exist and be online before we produce a result.
	if agent.ClientID == "" {
		return RunActionOutput{}, fmt.Errorf("unknown simulated mailbox %d; call list_agents", input.MailboxNumber)
	}
	if !agent.Online {
		return RunActionOutput{}, fmt.Errorf("simulated mailbox %d is offline", input.MailboxNumber)
	}
	if input.Action != "custom" && input.Command != "" {
		return RunActionOutput{}, fmt.Errorf("command is only accepted for the custom action")
	}
	// These strings describe simulated agents, not the Mac running this server.
	hostname, username := "LAB-WIN-22", `LAB\researcher`
	if agent.OS == "linux" {
		hostname, username = "lab-linux-23", "researcher"
	}
	var output string
	switch input.Action {
	case "ping":
		output = "pong"
	case "get_hostname":
		output = hostname
	case "get_os":
		output = agent.OS
	case "get_user":
		output = username
	case "custom":
		// Match recorded examples only. No shell or operating-system command
		// runs here, even though the input resembles a command line.
		switch strings.TrimSpace(input.Command) {
		case "hostname":
			output = hostname
		case "whoami":
			output = username
		case "echo hello":
			output = "hello"
		default:
			return RunActionOutput{}, fmt.Errorf("no custom command fixture for %q; use hostname, whoami, or echo hello", input.Command)
		}
	case "shutdown":
		output = "simulated shutdown acknowledged; no machine or fixture state was changed"
	default:
		return RunActionOutput{}, fmt.Errorf("unsupported action %q", input.Action)
	}
	// Return the same result shape for every action so Claude can associate
	// the output with its requested mailbox and action. Only TaskID varies.
	return RunActionOutput{
		Simulated: true, MailboxNumber: agent.MailboxNumber, ClientID: agent.ClientID,
		TaskID: "sim-" + rand.Text(), Action: input.Action, Status: "success", Output: output,
	}, nil
}
