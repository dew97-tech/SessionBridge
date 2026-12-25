package restore

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/sqlitesnap"
)

// Conflict policy names.
const (
	PolicySmart         = "smart"
	PolicyKeepNewer     = "keep-newer"
	PolicyKeepRicher    = "keep-richer"
	PolicySkipExisting  = "skip-existing"
	PolicyPreferArchive = "prefer-archive"
)

// ConflictInfo describes a diverged file where timestamp and content richness disagree
// or where user intervention may be helpful.
type ConflictInfo struct {
	SessionKey   string `json:"session_key,omitempty"`
	Profile      string `json:"profile,omitempty"`
	Title        string `json:"title,omitempty"`
	Project      string `json:"project,omitempty"`
	Rel          string `json:"rel"`
	LivePath     string `json:"live_path"`
	LiveTime     string `json:"live_time,omitempty"`
	ArchiveTime  string `json:"archive_time,omitempty"`
	LiveTurns    int    `json:"live_turns,omitempty"`
	ArchiveTurns int    `json:"archive_turns,omitempty"`
	Suggested    string `json:"suggested"`        // "keep" or "replace"
	Choice       string `json:"choice,omitempty"` // "", "live", or "archive"
	Reason       string `json:"reason"`
}

func effectivePolicy(p string) string {
	switch p {
	case PolicySmart, PolicyKeepNewer, PolicyKeepRicher, PolicySkipExisting, PolicyPreferArchive:
		return p
	default:
		return PolicySmart
	}
}

type fileDecision struct {
	action   string // "identical", "replace", "keep"
	reason   string
	conflict *ConflictInfo
}

func decideFile(policy string, choices map[string]string, sessionKey, rel, livePath string, archived archive.FileEntry, liveRow, archRow sqlitesnap.Row) fileDecision {
	pol := effectivePolicy(policy)

	// 1. Identical content never needs replacing or quarantining.
	if archived.SHA256 != "" {
		if _, h, err := archive.HashFile(livePath); err == nil && h == archived.SHA256 {
			return fileDecision{action: "identical", reason: "identical content (SHA-256 match)"}
		}
	}

	// 2. Explicit user override per session key or relative file path.
	userChoice := ""
	if len(choices) > 0 {
		for _, k := range []string{rel, sessionKey} {
			if k == "" {
				continue
			}
			if c := choices[k]; c == "archive" || c == "live" {
				userChoice = c
				break
			}
		}
	}

	if userChoice == "" && pol == PolicySkipExisting {
		return fileDecision{action: "keep", reason: "skip-existing policy"}
	}
	if userChoice == "" && pol == PolicyPreferArchive {
		return fileDecision{action: "replace", reason: "prefer-archive policy"}
	}

	// 3. Gather semantic timestamps & richness metrics.
	liveTime, liveTimeOK := liveTimestamp(livePath, liveRow)
	archTime, archTimeOK := archiveTimestamp(archived, archRow)
	if !liveTimeOK || !archTimeOK {
		liveTime = walAwareModTime(livePath)
		archTime = archived.ModTime
	}

	liveTurns := liveRichness(livePath, liveRow)
	archTurns := archiveRichness(archived, archRow)

	liveNewer := !liveTime.IsZero() && !archTime.IsZero() && liveTime.After(archTime.Add(2*time.Second))

	var smartConflict *ConflictInfo
	if pol == PolicySmart {
		smartConflict = buildSmartConflict(sessionKey, rel, livePath, liveTime, archTime, liveTurns, archTurns, liveNewer)
	}

	if userChoice != "" {
		if smartConflict != nil {
			smartConflict.Choice = userChoice
		}
		if userChoice == "archive" {
			return fileDecision{action: "replace", reason: "user selected archive copy", conflict: smartConflict}
		}
		return fileDecision{action: "keep", reason: "user kept live copy", conflict: smartConflict}
	}

	if pol == PolicyKeepRicher {
		if liveTurns > 0 || archTurns > 0 {
			if liveTurns > archTurns {
				return fileDecision{action: "keep", reason: "live copy has more turns/steps"}
			}
			if archTurns > liveTurns {
				return fileDecision{action: "replace", reason: "archive copy has more turns/steps"}
			}
		} else {
			if st, err := os.Stat(livePath); err == nil && archived.Size > 0 {
				if st.Size() > archived.Size {
					return fileDecision{action: "keep", reason: "live copy is larger"}
				}
				if archived.Size > st.Size() {
					return fileDecision{action: "replace", reason: "archive copy is larger"}
				}
			}
		}
		if liveNewer {
			return fileDecision{action: "keep", reason: "live copy is newer"}
		}
		return fileDecision{action: "replace"}
	}

	if pol == PolicyKeepNewer {
		if liveNewer {
			return fileDecision{action: "keep", reason: "live copy is newer"}
		}
		return fileDecision{action: "replace"}
	}

	// PolicySmart: semantic timestamp + richness divergence guardrail.
	if smartConflict != nil {
		return fileDecision{action: "keep", reason: smartConflict.Reason, conflict: smartConflict}
	}
	if liveNewer {
		return fileDecision{action: "keep", reason: "live copy is newer"}
	}

	return fileDecision{action: "replace"}
}

func buildSmartConflict(sessionKey, rel, livePath string, liveTime, archTime time.Time, liveTurns, archTurns int, liveNewer bool) *ConflictInfo {
	var reason string
	if liveNewer {
		if liveTurns > 0 && archTurns > liveTurns {
			reason = "live copy is newer, but archive has more turns/steps (possible clock skew or diverged branches)"
		}
	} else if archTurns > 0 && liveTurns > archTurns {
		reason = "archive appears newer, but live copy has more turns/steps (kept live to prevent data loss)"
	}
	if reason == "" {
		return nil
	}
	return &ConflictInfo{
		SessionKey:   sessionKey,
		Rel:          rel,
		LivePath:     livePath,
		LiveTime:     liveTime.UTC().Format(time.RFC3339),
		ArchiveTime:  archTime.UTC().Format(time.RFC3339),
		LiveTurns:    liveTurns,
		ArchiveTurns: archTurns,
		Suggested:    "keep",
		Reason:       reason,
	}
}

func walAwareModTime(livePath string) time.Time {
	st, err := os.Stat(livePath)
	if err != nil {
		return time.Time{}
	}
	mod := st.ModTime()
	if w, err := os.Stat(livePath + "-wal"); err == nil && w.ModTime().After(mod) {
		mod = w.ModTime()
	}
	return mod
}

func liveTimestamp(livePath string, liveRow sqlitesnap.Row) (time.Time, bool) {
	if len(liveRow) > 0 {
		if t, ok := rowTime(liveRow); ok {
			return t, true
		}
	}
	if strings.HasSuffix(livePath, ".jsonl") {
		if t, _, ok := inspectJSONL(livePath); ok {
			return t, true
		}
	}
	return time.Time{}, false
}

func archiveTimestamp(archived archive.FileEntry, archRow sqlitesnap.Row) (time.Time, bool) {
	if len(archRow) > 0 {
		if t, ok := rowTime(archRow); ok {
			return t, true
		}
	}
	if !archived.ModTime.IsZero() {
		return archived.ModTime, false
	}
	return time.Time{}, false
}

func rowTime(row sqlitesnap.Row) (time.Time, bool) {
	for _, k := range []string{"last_user_input_time", "last_modified_time"} {
		if v, ok := row[k]; ok {
			s := v.String()
			for _, layout := range []string{"2006-01-02 15:04:05.999999999-07:00", time.RFC3339Nano, "2006-01-02 15:04:05"} {
				if t, err := time.Parse(layout, s); err == nil && t.Year() > 2000 {
					return t.UTC(), true
				}
			}
		}
	}
	return time.Time{}, false
}

func liveRichness(livePath string, liveRow sqlitesnap.Row) int {
	if len(liveRow) > 0 {
		if n, err := strconv.Atoi(liveRow["step_count"].String()); err == nil && n > 0 {
			return n
		}
	}
	if strings.HasSuffix(livePath, ".jsonl") {
		_, lines, _ := inspectJSONL(livePath)
		return lines
	}
	return 0
}

func archiveRichness(archived archive.FileEntry, archRow sqlitesnap.Row) int {
	if len(archRow) > 0 {
		if n, err := strconv.Atoi(archRow["step_count"].String()); err == nil && n > 0 {
			return n
		}
	}
	return archived.Lines
}

// countTranscripts fills in Lines for the chosen sessions' JSONL transcripts by reading them from
// the archive. Without it a shorter archived chat could replace a longer live one unnoticed.
func countTranscripts(archivePath string, chosen []archive.SessionEntry, files map[string]archive.FileEntry) error {
	want := map[string]bool{}
	for _, s := range chosen {
		for _, ap := range s.Files {
			if _, ok := files[ap]; ok && strings.HasSuffix(ap, ".jsonl") {
				want[ap] = true
			}
		}
	}
	if len(want) == 0 {
		return nil
	}
	return archive.Read(archivePath, want, func(fe archive.FileEntry, r io.Reader) error {
		_, lines, _ := inspectJSONLReader(r)
		f := files[fe.Path]
		f.Lines = lines
		files[fe.Path] = f
		return nil
	})
}

func inspectJSONL(path string) (lastTS time.Time, nonEmptyLines int, hasTS bool) {
	f, err := os.Open(path)
	if err != nil {
		return time.Time{}, 0, false
	}
	defer f.Close()
	return inspectJSONLReader(f)
}

func inspectJSONLReader(src io.Reader) (lastTS time.Time, nonEmptyLines int, hasTS bool) {
	r := bufio.NewReaderSize(src, 256*1024)
	for {
		line, err := r.ReadBytes('\n')
		trimmed := strings.TrimSpace(string(line))
		if trimmed != "" {
			nonEmptyLines++
			if strings.Contains(trimmed, `"timestamp"`) {
				var v struct {
					Timestamp string `json:"timestamp"`
				}
				if json.Unmarshal([]byte(trimmed), &v) == nil && v.Timestamp != "" {
					if t, perr := time.Parse(time.RFC3339Nano, v.Timestamp); perr == nil && t.Year() > 2000 {
						if !hasTS || t.After(lastTS) {
							lastTS = t.UTC()
							hasTS = true
						}
					}
				}
			}
		}
		if err != nil {
			break
		}
	}
	return lastTS, nonEmptyLines, hasTS
}
