package github

import "time"

// represents the data gundo sends to github when creating an issue
// go converts into json when used
type IssueRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

// represents the data gundo recieves back when an issue was created and extracts number, title, and url
// go recieves the json and breaks it into a struct data type
type IssueResponse struct {
	Number  int    `json:"number"`
	Title   string `json:"title"`
	HTMLURL string `json:"html_url"`
}

// recieves the issue comment with comment info/metadata
type IssueComment struct {
	// keeps track of what has been processed
	ID int64 `json:"id"`
	// message of comment (will contain gundo message)
	Body string `json:"body"`
	// Use GitHub's creation time for retrieval, not the message author's clock.
	CreatedAt time.Time `json:"created_at"`
}

type CommentRequest struct {
	Body string `json:"body"`
}

type GitHubErrorResponse struct {
	Message string `json:"message"`
}
