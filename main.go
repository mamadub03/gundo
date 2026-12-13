package main

import (
	"fmt"
	"os"
	"time"
	"uuid"

	"gundo/internal/controller"
	"gundo/internal/github"
	"gundo/internal/protocol"
)

// setup a runclient + a runcontroller for testing purposes

func runClient() {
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

		issue := github.IssueRequest{
			Title: "Gundo Client - " + clientID,
			Body:  "Gundo client mailbox",
		}

		createdIssue, err := github.CreateIssue(issue)
		if err != nil {
			fmt.Printf("Failed to create mailbox: %v\n", err)
			return
		}

		state = ClientState{
			ClientID:    clientID,
			IssueNumber: createdIssue.Number,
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

	client := newClient(state.ClientID)

	// seperate go routine to run the heartbeast concurrent with poll tasks
	go client.heartbeatLoop(state.IssueNumber)

	client.pollTasks(state.IssueNumber)
}

// The menu selects existing actions; transport and result correlation stay shared.
func runCommandMenu(console *operatorConsole, client controller.ManagedClient) {
	labels := []string{"Ping", "Get hostname", "Get operating system", "Get current user", "Custom command…", "Shutdown…", "Back to agents"}
	actions := []string{"ping", "get_hostname", "get_os", "get_user", "custom", "shutdown"}
	// Clear only when entering the agent; retain its action/result transcript.
	console.screen()
	console.agentHeading(client)
	for {
		choice, err := console.selectItem("Select an action", labels)
		if err != nil || choice == len(actions) {
			return
		}
		action := actions[choice]
		command := ""
		if action == "custom" {
			command, err = console.line("  Command (empty to cancel): ")
			if err != nil {
				return
			}
			if command == "" {
				continue
			}
		}
		if action == "shutdown" {
			answer, err := console.line(fmt.Sprintf("  Shut down agent on Issue #%d? Type yes: ", client.IssueNumber))
			if err != nil {
				return
			}
			if answer != "yes" {
				continue
			}
		}
		task := protocol.CreateTaskMessage(action)
		task.TargetClientID = client.ClientID
		task.Command = command
		started := time.Now()
		fmt.Fprintf(console.out, "\n  Sending %s · Issue #%d\n", labels[choice], client.IssueNumber)
		if command != "" {
			fmt.Fprintf(console.out, "  Command  %s\n", consoleLabel(command))
		}
		fmt.Fprintf(console.out, "  Task     %s\n", task.TaskID)
		result, err := controller.RunAction(client, task, func() {
			fmt.Fprintln(console.out, console.style("33", "  Task posted. Waiting for result…"))
		})
		if err != nil {
			console.failure(err)
			continue
		}
		console.result(labels[choice], task.TaskID, result, time.Since(started))
	}
}

func runController() {
	console := newOperatorConsole()
	operations := controller.New()
	operations.ReportDiscoveryError = func(issue int, err error) {
		fmt.Printf("Could not read Issue #%d: %s\n", issue, consoleLabel(err.Error()))
	}
	showOffline := true
	for {
		console.screen()
		fmt.Fprintln(console.out, "\n  Discovering agents…")
		clients, err := operations.ListAgents()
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
		notice := ""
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
			runCommandMenu(console, selected)
			break
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("  go run . client")
		fmt.Println("  go run . controller")
		fmt.Println("  go run . setup  (save or replace the GitHub token)")
		return
	}

	switch os.Args[1] {
	case "client", "controller":
		// Load once before enrollment or background work; missing credentials prompt here.
		if err := github.InitializeGitHubToken(); err != nil {
			fmt.Fprintf(os.Stderr, "Authentication setup failed: %v\n", err)
			os.Exit(1)
		}
		if os.Args[1] == "client" {
			runClient()
		} else {
			runController()
		}
	case "setup":
		// Credential replacement does not load or change the client's identity file.
		if err := github.SetupGitHubToken(); err != nil {
			fmt.Fprintf(os.Stderr, "Token setup failed: %v\n", err)
			os.Exit(1)
		}

	default:
		fmt.Println("Unknown mode:", os.Args[1])
	}
}
