package shared

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Setup checks identity first: a public Issues endpoint alone could succeed
// without proving authentication. These GETs do not establish write permission.
func validateGitHubToken(client *http.Client, token string) error {
	checks := []struct {
		url      string
		identity bool
	}{
		{"https://api.github.com/user", true},
		{githubRepositoryAPI + "/issues?state=all&per_page=1", false},
	}
	for _, check := range checks {
		if err := checkTokenEndpoint(client, token, check.url, check.identity); err != nil {
			return err
		}
	}
	return nil
}

func checkTokenEndpoint(client *http.Client, token, endpoint string, identity bool) error {
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("could not construct authentication check")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2026-03-10")
	req.Header.Set("User-Agent", "gundo")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach GitHub during token validation; check the network and retry setup")
	}
	defer resp.Body.Close()
	// Do not print response bodies or transport errors that could echo a secret.
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return fmt.Errorf("GitHub rejected the token; check whether it is invalid, expired, or revoked")
	case http.StatusForbidden:
		return fmt.Errorf("GitHub denied validation (403); check permissions, repository policy, or rate limits")
	case http.StatusNotFound:
		return fmt.Errorf("GitHub resource unavailable (404); check repository access and existence")
	case http.StatusTooManyRequests:
		return fmt.Errorf("GitHub rate limited validation (429); retry setup later")
	default:
		return fmt.Errorf("GitHub validation returned HTTP %d; token was not saved", resp.StatusCode)
	}
	if identity {
		var user struct {
			ID int64 `json:"id"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&user); err != nil || user.ID <= 0 {
			return fmt.Errorf("GitHub returned an invalid identity response; token was not saved")
		}
	} else {
		var issues []IssueResponse
		if err := json.NewDecoder(resp.Body).Decode(&issues); err != nil || issues == nil {
			return fmt.Errorf("GitHub returned an invalid Issues response; token was not saved")
		}
	}
	return nil
}

func CreateIssue(issue IssueRequest) (IssueResponse, error) {

	// turn the issue struct to JSON
	jsonData, err := json.Marshal(issue)
	if err != nil {
		return IssueResponse{}, fmt.Errorf("error marshalling JSON: %w", err)
	}

	fmt.Println(string(jsonData))

	// create a new HTTP requqest to the API endpoint
	req, err := http.NewRequest(http.MethodPost, githubRepositoryAPI+"/issues", bytes.NewBuffer(jsonData))
	if err != nil {
		return IssueResponse{}, fmt.Errorf("error creating request: %w", err)
	}

	// set the necessary headers for the request
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-GitHub-Api-Version", "2026-03-10")
	req.Header.Set("User-Agent", "gundo")

	token, err := currentGitHubToken()
	if err != nil {
		return IssueResponse{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	// setting up the client to send the request and get the response
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return IssueResponse{}, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	// 201 failure check handler
	if resp.StatusCode != http.StatusCreated {
		var gitHubError GitHubErrorResponse
		decoder := json.NewDecoder(resp.Body)
		err = decoder.Decode(&gitHubError)
		if err != nil {
			return IssueResponse{}, fmt.Errorf("error decoding GitHub error response: %w", err)
		}
		return IssueResponse{}, fmt.Errorf("GitHub request failed: %s, message: %s", resp.Status, gitHubError.Message)
	}

	// create a decoder to read the response body and decode it into the IssueResponse struct
	var createdIssue IssueResponse
	decoder := json.NewDecoder(resp.Body)

	// decode the JSON response into the createdIssue struct (points to the struct addy)
	err = decoder.Decode(&createdIssue)
	if err != nil {
		return IssueResponse{}, fmt.Errorf("error decoding JSON: %w", err)
	}

	return createdIssue, nil
}

// do not remove... used in credentials_test.go to test the GitHub API without making real requests
func getIssue(issueNumber int) (IssueResponse, error) {

	url := fmt.Sprintf("%s/issues/%d", githubRepositoryAPI, issueNumber)

	// create a new HTTP request to the API endpoint
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return IssueResponse{}, fmt.Errorf("error creating request: %w", err)
	}

	// set the necessary headers for the request
	req.Header.Set("X-GitHub-Api-Version", "2026-03-10")
	req.Header.Set("User-Agent", "gundo")

	token, err := currentGitHubToken()
	if err != nil {
		return IssueResponse{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	// setting up the client to send the request and get the response
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return IssueResponse{}, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	// 200 failure check handler
	if resp.StatusCode != http.StatusOK {
		var gitHubError GitHubErrorResponse
		decoder := json.NewDecoder(resp.Body)
		err = decoder.Decode(&gitHubError)
		if err != nil {
			return IssueResponse{}, fmt.Errorf("error decoding GitHub error response: %w", err)
		}
		return IssueResponse{}, fmt.Errorf("GitHub request failed: %s, message: %s", resp.Status, gitHubError.Message)
	}

	// create a decoder to read the response body and decode it into the IssueResponse struct
	var issue IssueResponse
	decoder := json.NewDecoder(resp.Body)

	// decode the JSON response into the issue struct (points to the struct addy)
	err = decoder.Decode(&issue)

	if err != nil {
		return IssueResponse{}, fmt.Errorf("error decoding JSON: %w", err)
	}

	return issue, nil

}

func ListComments(issueNumber int) ([]IssueComment, error) {
	return ListCommentsSince(issueNumber, time.Time{})
}

// A zero boundary keeps full-history reads available for the initial baseline.
func ListCommentsSince(issueNumber int, since time.Time) ([]IssueComment, error) {
	token, err := currentGitHubToken()
	if err != nil {
		return nil, err
	}
	return ListCommentsSinceWithClient(issueNumber, &http.Client{Timeout: 20 * time.Second}, token, since)
}

// The injected client lets tests exercise real pagination with in-memory HTTP
// responses, without reading credentials or contacting GitHub.
func listCommentsWithClient(issueNumber int, client *http.Client, token string) ([]IssueComment, error) {
	return ListCommentsSinceWithClient(issueNumber, client, token, time.Time{})
}

func ListCommentsSinceWithClient(issueNumber int, client *http.Client, token string, since time.Time) ([]IssueComment, error) {
	nextURL := fmt.Sprintf(
		"%s/issues/%d/comments?per_page=100",
		githubRepositoryAPI, issueNumber,
	)
	if !since.IsZero() {
		// Filter on GitHub before downloading pages. Keep this boundary fixed for
		// the entire read, following the returned next links just as in Phase 1.
		nextURL += "&since=" + url.QueryEscape(since.UTC().Format(time.RFC3339))
	}
	var comments []IssueComment
	visited := make(map[string]bool)
	for nextURL != "" {
		// A broken next link must produce an error, not an endless request loop.
		if visited[nextURL] {
			return nil, fmt.Errorf("comment pagination repeated a page URL")
		}
		visited[nextURL] = true

		page, headers, err := fetchCommentPage(client, token, nextURL)
		if err != nil {
			// Discard earlier pages: callers must never treat partial history as complete.
			return nil, err
		}
		// GitHub returns ascending IDs; appending pages preserves caller ordering.
		comments = append(comments, page...)
		nextURL, err = nextCommentPage(nextURL, headers.Values("Link"))
		if err != nil {
			return nil, err
		}
	}
	return comments, nil
}

// Keep each response's lifetime inside one call so its body is closed before
// requesting the next page, rather than deferring every close until the end.
func fetchCommentPage(client *http.Client, token, pageURL string) ([]IssueComment, http.Header, error) {
	req, err := http.NewRequest(http.MethodGet, pageURL, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("error creating comment page request: %w", err)
	}
	req.Header.Set("X-GitHub-Api-Version", "2026-03-10")
	req.Header.Set("User-Agent", "gundo")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("error fetching comment page: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var gitHubError GitHubErrorResponse
		if err := json.NewDecoder(resp.Body).Decode(&gitHubError); err != nil {
			return nil, nil, fmt.Errorf("GitHub comment page returned status %d: %w", resp.StatusCode, err)
		}
		return nil, nil, fmt.Errorf("GitHub comment page returned status %d: %s", resp.StatusCode, gitHubError.Message)
	}
	var comments []IssueComment
	if err := json.NewDecoder(resp.Body).Decode(&comments); err != nil {
		return nil, nil, fmt.Errorf("error decoding comment page: %w", err)
	}
	return comments, resp.Header, nil
}

// Missing Link/next is normal, even for a full 100-comment page. Follow the
// server's links instead of guessing page numbers from the number of comments.
func nextCommentPage(pageURL string, headers []string) (string, error) {
	current, err := url.Parse(pageURL)
	if err != nil {
		return "", fmt.Errorf("invalid current comment page URL: %w", err)
	}
	var next string
	for _, header := range headers {
		links, err := splitCommentLinks(header)
		if err != nil {
			return "", err
		}
		for _, link := range links {
			target, params, ok := strings.Cut(strings.TrimPrefix(link, "<"), ">")
			if !strings.HasPrefix(link, "<") || !ok || target == "" {
				return "", fmt.Errorf("malformed comment pagination link")
			}
			// Link parameters use the same quoted key=value form as MIME parameters.
			_, attributes, err := mime.ParseMediaType("application/link" + params)
			if err != nil || attributes["rel"] == "" {
				return "", fmt.Errorf("malformed comment pagination parameters")
			}
			for _, relation := range strings.Fields(attributes["rel"]) {
				if relation != "next" {
					continue
				}
				if next != "" {
					return "", fmt.Errorf("multiple next links in comment pagination")
				}
				reference, err := url.Parse(target)
				if err != nil {
					return "", fmt.Errorf("invalid next comment page URL: %w", err)
				}
				// url.Parse leaves query escapes unchecked; reject malformed cursors too.
				if _, err := url.ParseQuery(reference.RawQuery); err != nil {
					return "", fmt.Errorf("invalid next comment page query: %w", err)
				}
				resolved := current.ResolveReference(reference)
				// Every page carries authorization; never forward it to another origin.
				if resolved.Scheme != "https" || resolved.Host != current.Host || resolved.User != nil || resolved.Fragment != "" {
					return "", fmt.Errorf("next comment page URL must remain on the GitHub API origin")
				}
				next = resolved.String()
			}
		}
	}
	return next, nil
}

// Commas separate links, except inside <URLs> or quoted parameter values.
func splitCommentLinks(header string) ([]string, error) {
	var links []string
	start := 0
	inURL, quoted, escaped := false, false, false
	for i, char := range header {
		switch {
		case escaped:
			escaped = false
		case quoted && char == '\\':
			escaped = true
		case !inURL && char == '"':
			quoted = !quoted
		case !quoted && char == '<':
			if inURL {
				return nil, fmt.Errorf("malformed comment pagination link")
			}
			inURL = true
		case !quoted && char == '>':
			if !inURL {
				return nil, fmt.Errorf("malformed comment pagination link")
			}
			inURL = false
		case !inURL && !quoted && char == ',':
			links = append(links, strings.TrimSpace(header[start:i]))
			start = i + 1
		}
	}
	if inURL || quoted || escaped {
		return nil, fmt.Errorf("unterminated comment pagination link")
	}
	links = append(links, strings.TrimSpace(header[start:]))
	return links, nil
}

func CreateComment(issueNumber int, message GundoMessage) error {
	_, err := CreateCommentWithMetadata(issueNumber, message)
	return err
}

// CreateCommentWithContext sends a comment with context cancellation and a bounded timeout.
func CreateCommentWithContext(ctx context.Context, issueNumber int, message GundoMessage, timeout time.Duration) error {
	token, err := currentGitHubToken()
	if err != nil {
		return err
	}
	_, err = createCommentWithContextAndClient(ctx, issueNumber, message, &http.Client{Timeout: timeout}, token)
	return err
}

// Retain the created task's transport bookmark before waiting for its result.
// Heartbeat/result callers can continue using the error-only CreateComment API.
func CreateCommentWithMetadata(issueNumber int, message GundoMessage) (IssueComment, error) {
	token, err := currentGitHubToken()
	if err != nil {
		return IssueComment{}, err
	}
	return CreateCommentWithClient(issueNumber, message, &http.Client{Timeout: 20 * time.Second}, token)
}

func CreateCommentWithClient(issueNumber int, message GundoMessage, client *http.Client, token string) (IssueComment, error) {
	return createCommentWithContextAndClient(context.Background(), issueNumber, message, client, token)
}

func createCommentWithContextAndClient(ctx context.Context, issueNumber int, message GundoMessage, client *http.Client, token string) (IssueComment, error) {

	// FLOW: take GundoMessage --> marshal to JSON --> create comment request struct --> marshal to JSON --> send POST request to GitHub API

	// marshal GundoMessage to JSON
	jsonData, err := json.Marshal(message)
	if err != nil {
		return IssueComment{}, fmt.Errorf("error marshalling JSON: %w", err)
	}

	// wrap the JSON data into a CommentRequest struct
	commentRequest := CommentRequest{
		Body: string(jsonData),
	}

	// marshal the CommentRequest struct to JSON to be sent in the request body
	commentJSON, err := json.Marshal(commentRequest)
	if err != nil {
		return IssueComment{}, fmt.Errorf("error marshalling comment JSON: %w", err)
	}

	// post process to put comment on the issue number
	url := fmt.Sprintf("%s/issues/%d/comments", githubRepositoryAPI, issueNumber)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(commentJSON))
	if err != nil {
		return IssueComment{}, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-GitHub-Api-Version", "2026-03-10")
	req.Header.Set("User-Agent", "gundo")

	req.Header.Set("Authorization", "Bearer "+token)

	// setting up the client to send the request and get the response to ensure the comment was created successfully
	resp, err := client.Do(req)
	if err != nil {
		return IssueComment{}, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		var gitHubError GitHubErrorResponse
		decoder := json.NewDecoder(resp.Body)
		err = decoder.Decode(&gitHubError)
		if err != nil {
			return IssueComment{}, fmt.Errorf("error decoding GitHub error response: %w", err)
		}
		return IssueComment{}, fmt.Errorf("GitHub request failed: %s, message: %s", resp.Status, gitHubError.Message)
	}

	var created IssueComment
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		return IssueComment{}, fmt.Errorf("comment was created but its response could not be decoded: %w", err)
	}
	if created.ID <= 0 || created.CreatedAt.IsZero() {
		return IssueComment{}, fmt.Errorf("comment was created but its ID or created_at is missing")
	}
	return created, nil
}

func ListIssues() ([]IssueResponse, error) {

	// grab issues that are available and represent each agent

	token, err := currentGitHubToken()
	if err != nil {
		return nil, err
	}

	url := githubRepositoryAPI + "/issues?state=open&per_page=100"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "gundo")

	client := &http.Client{Timeout: 20 * time.Second}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error listing issues: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var githubErr GitHubErrorResponse

		if err := json.NewDecoder(resp.Body).Decode(&githubErr); err != nil {
			return nil, fmt.Errorf(
				"GitHub returned status %d",
				resp.StatusCode,
			)
		}

		return nil, fmt.Errorf(
			"GitHub error: %s",
			githubErr.Message,
		)
	}

	var issues []IssueResponse

	// decode results on the response body into issues struct if not give erro

	if err := json.NewDecoder(resp.Body).Decode(&issues); err != nil {
		return nil, fmt.Errorf("error decoding issues: %w", err)
	}

	return issues, nil
}
