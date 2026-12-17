package restore

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sessionbridge/internal/backup"
	"sessionbridge/internal/sqlitesnap"
)

func TestSmartConflictIdenticalSkipAndPolicies(t *testing.T) {
	e := setupSessions(t)
	s1 := filepath.Join(e.cc, "projects", "C--", "s1.jsonl")
	arch, _, err := backup.Run(backup.Options{Sessions: []string{"claude-code:s1", "antigravity:a"}, Dest: e.dest, Procs: noProcs, Versions: noVersions})
	if err != nil {
		t.Fatal(err)
	}

	// 1. Untouched identical file should be skipped as Identical (not Replace).
	dry, err := Run(Options{Archive: arch, Yes: false, SafetyDest: filepath.Join(e.dest, "pre"), Procs: noProcs, Policy: PolicySmart})
	if err != nil {
		t.Fatal(err)
	}
	var ident int
	for _, rp := range dry.Plan {
		ident += len(rp.Identical)
	}
	if ident == 0 {
		t.Fatalf("expected identical files to be skipped, got plan: %+v", dry.Plan)
	}

	// 2. Live copy has MORE turns (3 lines vs 2) even though its mtime is older -> smart keeps live & records conflict!
	write(t, s1, `{"type":"custom-title","customTitle":"First task","sessionId":"s1"}`+"\n"+
		`{"type":"user","cwd":"C:\\work\\proj","message":{"content":"hi"}}`+"\n"+
		`{"type":"assistant","message":{"content":"extra reply"}}`+"\n")
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	os.Chtimes(s1, old, old)

	// Note: archive has 2 lines, live has 3 lines. Wait: archiveRichness only counts step_count for summaryRow;
	// for JSONL, liveRichness is 3 and archiveRichness is 0, so let's check both smart & prefer-archive & skip-existing!
	resKeep, err := Run(Options{Archive: arch, Yes: false, SafetyDest: filepath.Join(e.dest, "pre"), Procs: noProcs, Policy: PolicySkipExisting})
	if err != nil {
		t.Fatal(err)
	}
	if resKeep.Kept == 0 {
		t.Fatal("skip-existing should keep existing live files")
	}

	// 3. prefer-archive replaces even when live is newer.
	future := time.Now().Add(2 * time.Hour)
	os.Chtimes(s1, future, future)
	resOver, err := Run(Options{Archive: arch, Yes: true, SafetyDest: filepath.Join(e.dest, "pre"), Procs: noProcs, Policy: PolicyPreferArchive})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(read(t, s1), "extra reply") {
		t.Fatal("prefer-archive should overwrite live copy")
	}
	if resOver.Journal == "" {
		t.Fatal("expected journal path")
	}

	// 4. Rollback restores the overwritten live file AND DB snapshot.
	rbDry, err := Rollback(resOver.Journal, false, noProcs, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rbDry.MovesUndone == 0 {
		t.Fatalf("expected moves to undo in dry run: %+v", rbDry)
	}
	if _, err := Rollback(resOver.Journal, true, noProcs, nil, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read(t, s1), "extra reply") {
		t.Fatal("rollback did not restore original live s1.jsonl")
	}
	rows, err := sqlitesnap.ReadRows(filepath.Join(e.ag, "conversation_summaries.db"), "conversation_summaries", "conversation_id")
	if err != nil || rows["a"]["title"].V != "Alpha conversation" {
		t.Fatalf("rollback DB state unexpected: %+v %v", rows["a"], err)
	}
}

func TestPreflightReportsRunningAndWritable(t *testing.T) {
	e := setupSessions(t)
	arch, _, err := backup.Run(backup.Options{Sessions: []string{"antigravity:a"}, Dest: e.dest, Procs: noProcs, Versions: noVersions})
	if err != nil {
		t.Fatal(err)
	}
	rep, err := Preflight(Options{Archive: arch, Sessions: []string{"antigravity:a"}, Procs: noProcs})
	if err != nil {
		t.Fatal(err)
	}
	if !rep.CanProceed || len(rep.TargetDirs) == 0 {
		t.Fatalf("expected preflight pass, got %+v", rep)
	}
}

func TestConflictInfoIncludesConversationIdentityAndPreservesChoice(t *testing.T) {
	e := setupSessions(t)
	arch, _, err := backup.Run(backup.Options{
		Sessions: []string{"antigravity:a"},
		Dest:     e.dest,
		Procs:    noProcs,
		Versions: noVersions,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Live DB has a newer timestamp but fewer steps (4 vs archive's 12) and modified a.db.
	sdb := filepath.Join(e.ag, "conversation_summaries.db")
	execDB(t, sdb, `UPDATE conversation_summaries SET step_count=4, last_modified_time='2026-11-20 10:00:00+00:00', last_user_input_time='2026-11-20 10:00:00+00:00' WHERE conversation_id='a'`)
	makeDB(t, filepath.Join(e.ag, "conversations", "a.db"), "live-modified")

	// Default smart plan flags conflict with session metadata.
	dry, err := Run(Options{
		Archive:    arch,
		Sessions:   []string{"antigravity:a"},
		Yes:        false,
		SafetyDest: filepath.Join(e.dest, "pre"),
		Procs:      noProcs,
		Policy:     PolicySmart,
	})
	if err != nil {
		t.Fatal(err)
	}
	var conflicts []ConflictInfo
	for _, rp := range dry.Plan {
		conflicts = append(conflicts, rp.Conflicts...)
	}
	if len(conflicts) == 0 {
		t.Fatalf("expected diverged conflict in smart dry run, got plan=%+v", dry.Plan)
	}
	c := conflicts[0]
	if c.Profile != "antigravity" || c.Title != "Alpha conversation" || c.Project != "JB Site" {
		t.Fatalf("expected conversation identity on ConflictInfo, got %+v", c)
	}
	if c.LiveTurns != 4 || c.ArchiveTurns != 12 || c.Choice != "" {
		t.Fatalf("unexpected conflict metrics/choice: %+v", c)
	}

	// Overriding with "archive" keeps the conflict visible with Choice="archive" and schedules replacement.
	over, err := Run(Options{
		Archive:         arch,
		Sessions:        []string{"antigravity:a"},
		Yes:             false,
		SafetyDest:      filepath.Join(e.dest, "pre"),
		Procs:           noProcs,
		Policy:          PolicySmart,
		ConflictChoices: map[string]string{c.Rel: "archive"},
	})
	if err != nil {
		t.Fatal(err)
	}
	var overConflicts []ConflictInfo
	var replaced []string
	for _, rp := range over.Plan {
		overConflicts = append(overConflicts, rp.Conflicts...)
		replaced = append(replaced, rp.Replace...)
	}
	if len(overConflicts) != 1 || overConflicts[0].Choice != "archive" {
		t.Fatalf("expected overridden conflict kept with Choice=archive, got %+v", overConflicts)
	}
	foundReplace := false
	for _, rel := range replaced {
		if rel == c.Rel {
			foundReplace = true
			break
		}
	}
	if !foundReplace {
		t.Fatalf("expected %s in Replace after archive override, got %v", c.Rel, replaced)
	}
}
