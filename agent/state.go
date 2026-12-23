package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gundo/shared"
)

// when gundo is to restart, we would lose the who am I (clientID) + communication channel (IssueNumber)
// this creates a states for gundo to find and use info on itself

type ClientState struct {
	ClientID      string    `json:"client_id"`
	IssueNumber   int       `json:"issue_number"`
	LastCommentID int64     `json:"last_comment_id,omitempty"`
	LastCommentAt time.Time `json:"last_comment_at,omitempty"`
	HasCheckpoint bool      `json:"has_checkpoint,omitempty"`
}

func (s ClientState) checkpoint() shared.CommentCheckpoint {
	return shared.CommentCheckpoint{
		LastSeenCommentID: s.LastCommentID,
		CreatedAt:         s.LastCommentAt,
	}
}

func (s ClientState) withCheckpoint(cp shared.CommentCheckpoint) ClientState {
	s.LastCommentID = cp.LastSeenCommentID
	s.LastCommentAt = cp.CreatedAt
	s.HasCheckpoint = true
	return s
}

// helper used to figure out where the local state is stored
func getStatePath() (string, error) {

	// asks OS for user's config ddirectory
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("get config directory: %w", err)
	}

	// join the config directory to
	gundoDir := filepath.Join(configDir, "gundo")

	// create gundoDir folder and return the filepath + folder
	if err := os.MkdirAll(gundoDir, 0700); err != nil {
		return "", fmt.Errorf("create gundo directory: %w", err)
	}
	return filepath.Join(gundoDir, "state.json"), nil
}

// allows a restarted process to find it's state by loading it in
func loadState() (ClientState, error) {
	statePath, err := getStatePath()
	if err != nil {
		return ClientState{}, err
	}
	return loadStateFromPath(statePath)
}

func loadStateFromPath(statePath string) (ClientState, error) {
	data, err := os.ReadFile(statePath)
	if err != nil {
		return ClientState{}, err
	}

	var state ClientState

	// decodes and adds into JSON struct (in mem due to pointer) then returns state
	if err := json.Unmarshal(data, &state); err != nil {
		return ClientState{}, fmt.Errorf("parse client state: %w", err)
	}

	return state, nil
}

// opposite of load state in case the state file gets lost/dne
func saveState(state ClientState) error {
	statePath, err := getStatePath()
	if err != nil {
		return err
	}
	return saveStateToPath(statePath, state)
}

func saveStateToPath(statePath string, state ClientState) error {
	// marshalls the values of state into json
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal client state: %w", err)
	}

	// Write atomically via a sibling temp file so OS shutdown cannot leave state truncated.
	tmpFile, err := os.CreateTemp(filepath.Dir(statePath), ".state-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp client state: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := tmpFile.Chmod(0600); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("chmod temp client state: %w", err)
	}
	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("write temp client state: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("close temp client state: %w", err)
	}
	if err := os.Rename(tmpPath, statePath); err != nil {
		return fmt.Errorf("replace client state: %w", err)
	}
	cleanup = false
	return nil
}
