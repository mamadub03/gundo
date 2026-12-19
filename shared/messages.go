package shared

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"
)

// MaxCommentBodyChars is GitHub's character limit on Issue comment bodies.
const MaxCommentBodyChars = 65536

const (
	// Leave headroom for chunk metadata fields when sizing each marshaled comment.
	maxSafeCommentChars = 65000
	maxResultChunks     = 25
)

func GenerateTaskID() string {
	// generate a new UUID
	return uuid.New().String()
}

func CreateTaskMessage(action string) GundoMessage {

	// create a new GundoMessage struct with the provided action and a generated task ID
	message := GundoMessage{
		Type:      "task",
		TaskID:    GenerateTaskID(),
		Action:    action,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	return message
}

func ParseGundoMessage(body string) (GundoMessage, error) {
	var message GundoMessage

	//  unmarshals and packs JSON back into the GundoMessage struct
	err := json.Unmarshal([]byte(body), &message)
	if err != nil {
		return GundoMessage{}, fmt.Errorf("error unmarshalling JSON: %w", err)
	}

	return message, nil

}

// SplitResultMessage splits an oversized GundoMessage's Output across multiple
// GundoMessages so each marshaled JSON comment fits inside GitHub's 65,536-char limit.
// Splits prefer line ('\n') and whitespace boundaries to avoid cutting mid-line/word.
func SplitResultMessage(msg GundoMessage) ([]GundoMessage, error) {
	raw, err := json.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("marshal message: %w", err)
	}
	if utf8.RuneCount(raw) <= MaxCommentBodyChars {
		return []GundoMessage{msg}, nil
	}

	template := msg
	template.ChunkIndex = maxResultChunks
	template.TotalChunks = maxResultChunks

	var outputs []string
	remaining := msg.Output
	truncated := false

	for len(remaining) > 0 {
		if len(outputs) == maxResultChunks-1 {
			// Check whether everything remaining fits in the final allowed chunk.
			fitAll, err := maxOutputFit(template, remaining, maxSafeCommentChars)
			if err != nil {
				return nil, err
			}
			if fitAll < len(remaining) {
				truncNotice := fmt.Sprintf("\n\n[output truncated after %d chunks to stay within GitHub limits]", maxResultChunks)
				budget := maxSafeCommentChars - utf8.RuneCountInString(truncNotice)
				fit, err := maxOutputFit(template, remaining, budget)
				if err != nil {
					return nil, err
				}
				cut := chooseCleanCut(remaining, fit)
				outputs = append(outputs, remaining[:cut]+truncNotice)
				truncated = true
				break
			}
		}

		fit, err := maxOutputFit(template, remaining, maxSafeCommentChars)
		if err != nil {
			return nil, err
		}
		if fit == 0 {
			return nil, fmt.Errorf("message metadata exceeds GitHub comment limit")
		}
		cut := chooseCleanCut(remaining, fit)
		outputs = append(outputs, remaining[:cut])
		remaining = remaining[cut:]
	}

	if !truncated && len(outputs) == 0 {
		outputs = append(outputs, "")
	}

	total := len(outputs)
	chunks := make([]GundoMessage, total)
	for i, part := range outputs {
		chunk := msg
		chunk.Output = part
		if total > 1 {
			chunk.ChunkIndex = i + 1
			chunk.TotalChunks = total
		}
		encoded, err := json.Marshal(chunk)
		if err != nil {
			return nil, fmt.Errorf("marshal chunk %d/%d: %w", i+1, total, err)
		}
		if utf8.RuneCount(encoded) > MaxCommentBodyChars {
			return nil, fmt.Errorf("chunk %d/%d exceeded %d characters", i+1, total, MaxCommentBodyChars)
		}
		chunks[i] = chunk
	}
	return chunks, nil
}

// JoinChunkOutputs reassembles ordered chunk outputs while ensuring whitespace
// separates the last line of one chunk from the first line of the next.
func JoinChunkOutputs(parts []string) string {
	var b strings.Builder
	for i, part := range parts {
		if i > 0 && b.Len() > 0 && len(part) > 0 {
			prev := b.String()
			lastRune, _ := utf8.DecodeLastRuneInString(prev)
			firstRune, _ := utf8.DecodeRuneInString(part)
			if !unicode.IsSpace(lastRune) && !unicode.IsSpace(firstRune) {
				b.WriteByte('\n')
			}
		}
		b.WriteString(part)
	}
	return b.String()
}

// maxOutputFit binary-searches for the largest valid UTF-8 prefix of output whose
// marshaled GundoMessage JSON stays within charLimit runes.
func maxOutputFit(template GundoMessage, output string, charLimit int) (int, error) {
	if len(output) <= charLimit {
		template.Output = output
		encoded, err := json.Marshal(template)
		if err != nil {
			return 0, fmt.Errorf("marshal candidate chunk: %w", err)
		}
		if utf8.RuneCount(encoded) <= charLimit {
			return len(output), nil
		}
	}

	lo, hi := 0, min(len(output), charLimit)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		for mid > lo && mid < len(output) && !utf8.RuneStart(output[mid]) {
			mid--
		}
		if mid == lo {
			_, sz := utf8.DecodeRuneInString(output[lo:])
			if lo+sz > hi {
				break
			}
			mid = lo + sz
		}

		template.Output = output[:mid]
		encoded, err := json.Marshal(template)
		if err != nil {
			return 0, fmt.Errorf("marshal candidate chunk: %w", err)
		}
		if utf8.RuneCount(encoded) <= charLimit {
			lo = mid
		} else {
			hi = mid - 1
			for hi > lo && hi < len(output) && !utf8.RuneStart(output[hi]) {
				hi--
			}
		}
	}
	return lo, nil
}

// chooseCleanCut prefers cutting right after the last newline or whitespace
// inside s[:maxFit] so chunks do not split lines or words abruptly.
func chooseCleanCut(s string, maxFit int) int {
	if maxFit >= len(s) {
		return len(s)
	}
	prefix := s[:maxFit]
	if idx := strings.LastIndexByte(prefix, '\n'); idx > 0 {
		return idx + 1
	}
	for i := len(prefix); i > 0; {
		r, sz := utf8.DecodeLastRuneInString(prefix[:i])
		if unicode.IsSpace(r) && i-sz > 0 {
			return i
		}
		i -= sz
	}
	return maxFit
}
