package main

import (
	"fmt"
	"os"

	"gundo/agent"
	"gundo/controller"
	"gundo/shared"
)

// main is the only executable entrypoint. It dispatches into the selected role
// inside this process, so neither role needs a sibling binary or separate folder.
func main() {
	if len(os.Args) < 2 {
		fmt.Println("")
		return
	}

	// Both roles share the build-embedded credential. Initialize it once before
	// starting either role so the GitHub transport sees one process-wide token.
	if err := shared.InitializeGitHubToken(); err != nil {
		fmt.Fprintf(os.Stderr, "Authentication setup failed: %v\n", err)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "client", "agent":
		agent.Run()
	case "controller":
		controller.Run()
	default:
		fmt.Println("Unknown mode:", os.Args[1])
	}
}
