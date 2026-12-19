package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"gundo/shared"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("  go run . client")
		fmt.Println("  go run . controller")
		fmt.Println("  go run . setup  (save or replace the GitHub token)")
		return
	}

	switch os.Args[1] {
	case "client", "agent":
		runTarget("agent", os.Args[2:])
	case "controller":
		runTarget("controller", os.Args[2:])
	case "setup":
		// Credential replacement does not load or change the client's identity file.
		if err := shared.SetupGitHubToken(); err != nil {
			fmt.Fprintf(os.Stderr, "Token setup failed: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Println("Unknown mode:", os.Args[1])
	}
}

func runTarget(target string, args []string) {
	var cmd *exec.Cmd
	if binPath, ok := findTargetBinary(target); ok {
		cmd = exec.Command(binPath, args...)
	} else if info, err := os.Stat(target); err == nil && info.IsDir() {
		goArgs := append([]string{"run", "./" + target}, args...)
		cmd = exec.Command("go", goArgs...)
	} else {
		fmt.Fprintf(os.Stderr, "%s binary is not installed; run 'go build ./%s' or 'go install ./%s' from the gundo repository\n", target, target, target)
		os.Exit(1)
	}

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		fmt.Fprintf(os.Stderr, "Failed to run %s: %v\n", target, err)
		os.Exit(1)
	}
}

func findTargetBinary(target string) (string, bool) {
	binName := target
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}

	var candidates []string
	if exePath, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exePath), binName))
	}
	candidates = append(candidates, filepath.Join(target, binName))

	for _, candidate := range candidates {
		if isExecutableFile(candidate) {
			return candidate, true
		}
	}
	if pathBin, err := exec.LookPath(binName); err == nil && isExecutableFile(pathBin) {
		return pathBin, true
	}
	return "", false
}

func isExecutableFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	if runtime.GOOS == "windows" {
		return true
	}
	return info.Mode()&0111 != 0
}
