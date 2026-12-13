package github

import (
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestLoadGitHubTokenWithoutPrompt(t *testing.T) {
	old := githubToken
	t.Cleanup(func() { githubToken = old })
	keyring.MockInit()
	if err := LoadGitHubToken(); err == nil || !strings.Contains(err.Error(), "gundo setup") {
		t.Fatalf("missing credential should require terminal setup: %v", err)
	}
	if err := keyring.Set(credentialService, credentialAccount, " "); err != nil {
		t.Fatal(err)
	}
	if err := LoadGitHubToken(); err == nil {
		t.Fatal("empty stored credential accepted")
	}
	if err := keyring.Set(credentialService, credentialAccount, "fake-stored-token"); err != nil {
		t.Fatal(err)
	}
	if err := LoadGitHubToken(); err != nil {
		t.Fatal(err)
	}
	if token, err := currentGitHubToken(); err != nil || token != "fake-stored-token" {
		t.Fatal("saved credential not loaded")
	}
}
