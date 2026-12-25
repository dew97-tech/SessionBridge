package catalog

import (
	"bufio"
	"encoding/json"
	"io"
	"path"
	"strings"
	"time"
)

// Message is one readable turn of a chat.
type Message struct {
	Role string    `json:"role"` // "user" or "assistant"
	Text string    `json:"text"`
	Time time.Time `json:"time,omitzero"`
}

const maxMessageText = 4000

// IsTranscript reports whether an archive path is the main transcript of session id: Claude Code's
// JSONL, or the plain log Antigravity keeps beside its own database.
func IsTranscript(archivePath, id string) bool {
	if strings.HasPrefix(archivePath, "claude-code/") {
		return path.Base(archivePath) == id+".jsonl"
	}
	return strings.HasSuffix(archivePath, "brain/"+id+"/.system_generated/logs/transcript_full.jsonl")
}

// ReadMessages returns what the person and the assistant wrote. Tool calls, tool output, subagent
// turns and harness notes are left out; lines it does not understand are skipped.
func ReadMessages(src io.Reader) []Message {
	out := []Message{}
	EachMessage(src, func(m Message) bool {
		if t := []rune(m.Text); len(t) > maxMessageText {
			m.Text = string(t[:maxMessageText]) + "…"
		}
		out = append(out, m)
		return true
	})
	return out
}

// EachMessage calls fn with every full message, in order, until fn returns false.
func EachMessage(src io.Reader, fn func(Message) bool) {
	r := bufio.NewReaderSize(src, 1<<20)
	for {
		line, err := r.ReadBytes('\n')
		if m, ok := parseMessage(line); ok && !fn(m) {
			return
		}
		if err != nil {
			return
		}
	}
}

func parseMessage(line []byte) (Message, bool) {
	var v struct {
		Type        string    `json:"type"`
		Timestamp   time.Time `json:"timestamp"`
		IsMeta      bool      `json:"isMeta"`
		IsSidechain bool      `json:"isSidechain"`
		Message     struct {
			Content json.RawMessage `json:"content"`
		} `json:"message"`
		Source  string `json:"source"`  // Antigravity
		Content string `json:"content"` // Antigravity
	}
	if json.Unmarshal(line, &v) != nil || v.IsMeta || v.IsSidechain {
		return Message{}, false
	}
	m := Message{Role: v.Type, Time: v.Timestamp}
	switch {
	case v.Type == "user" || v.Type == "assistant":
		m.Text = allText(v.Message.Content)
	case strings.Contains(strings.ToUpper(v.Source), "USER"):
		m.Role, m.Text = "user", v.Content
	case strings.Contains(strings.ToUpper(v.Source), "MODEL"):
		m.Role, m.Text = "assistant", v.Content
	}
	m.Text = strings.TrimSpace(m.Text)
	if m.Text == "" {
		return Message{}, false
	}
	return m, true
}

// allText joins every text part of a message, unlike contentText, which wants only the first for a title.
func allText(raw json.RawMessage) string {
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &parts) != nil {
		return contentText(raw)
	}
	var out []string
	for _, p := range parts {
		if p.Type == "text" && !strings.HasPrefix(p.Text, "<") {
			out = append(out, p.Text)
		}
	}
	return strings.Join(out, "\n\n")
}
