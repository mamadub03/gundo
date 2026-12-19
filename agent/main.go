package main

import (
	"fmt"
	"os"

	"gundo/shared"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "setup" {
		if err := shared.SetupGitHubToken(); err != nil {
			fmt.Fprintf(os.Stderr, "Token setup failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if err := shared.InitializeGitHubToken(); err != nil {
		fmt.Fprintf(os.Stderr, "Authentication setup failed: %v\n", err)
		os.Exit(1)
	}
	Run()
}
