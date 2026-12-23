package shared

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

// embeddedGitHubToken is supplied to Go's linker at build time through
// "-ldflags=-X gundo/shared.embeddedGitHubToken=<token>". It is not read from
// an environment variable or persisted in Gundo's client state.
var embeddedGitHubToken string

// githubToken is initialized once before the controller or client starts its
// goroutines. GitHub API calls read this process-memory value for the lifetime
// of the process; the executable is responsible for providing it at build time.
var githubToken string

func currentGitHubToken() (string, error) {
	if githubToken == "" {
		return "", fmt.Errorf("GitHub authentication is not initialized; rebuild Gundo with an embedded token")
	}
	return githubToken, nil
}

// validateEmbeddedToken checks identity and Issues access against the exact
// configured repository. It intentionally does not create or modify resources.
func validateEmbeddedToken(token string) error {
	client := &http.Client{
		Timeout: 10 * time.Second,
		// Authentication validation must not follow a repository move or login redirect.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return validateGitHubToken(client, token)
}

// InitializeGitHubToken copies the build-embedded credential into the private
// process-memory value used by the GitHub transport. A missing or malformed
// credential prevents the controller or client from starting.
func InitializeGitHubToken() error {
	token := strings.TrimSpace(embeddedGitHubToken)
	if token == "" {
		return fmt.Errorf("executable was built without a GitHub token")
	}
	if strings.ContainsAny(token, "\r\n\t ") {
		return fmt.Errorf("embedded GitHub token must not contain whitespace")
	}
	if err := validateEmbeddedToken(token); err != nil {
		return err
	}
	githubToken = token
	return nil
}
