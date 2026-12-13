package github

import "testing"

func TestEmbeddedLabTokenBypassesCredentialStore(t *testing.T) {
	oldEmbedded, oldToken := embeddedGitHubToken, githubToken
	t.Cleanup(func() { embeddedGitHubToken, githubToken = oldEmbedded, oldToken })
	embeddedGitHubToken = "fake-embedded-lab-token"
	for _, initialize := range []func() error{InitializeGitHubToken, LoadGitHubToken} {
		githubToken = ""
		if err := initialize(); err != nil {
			t.Fatal(err)
		}
		if token, err := currentGitHubToken(); err != nil || token != embeddedGitHubToken {
			t.Fatal("embedded credential was not used")
		}
	}
	// setup must not prompt, validate via HTTP, or modify the stored credential
	// when the executable's credential can only be changed through a rebuild.
	if err := SetupGitHubToken(); err == nil {
		t.Fatal("embedded build allowed credential-store setup")
	}
}
