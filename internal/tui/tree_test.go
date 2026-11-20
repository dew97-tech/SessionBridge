package tui

import (
	"testing"
	"time"
)

func sample() *Tree {
	now := time.Now()
	return NewTree([]Item{
		{Key: "cc:1", Profile: "claude-code", Project: "RigNexus", Title: "Fix migration", Updated: now, Size: 10},
		{Key: "cc:2", Profile: "claude-code", Project: "RigNexus", Title: "Tenant scoping", Updated: now.Add(-time.Hour), Size: 20},
		{Key: "cc:3", Profile: "claude-code", Project: "seo", Title: "Keyword grouping", Updated: now.Add(-48 * time.Hour), Size: 5},
		{Key: "ag:1", Profile: "antigravity", Project: "seo_api", Title: "CSV registration", Updated: now.Add(-2 * time.Hour), Size: 7},
	})
}

func TestGroupingAndOrder(t *testing.T) {
	tr := sample()
	if len(tr.Groups) != 3 || tr.Groups[0].Label != "Claude Code · RigNexus" || tr.Groups[1].Label != "Antigravity · seo_api" {
		t.Fatalf("groups: %v %v", tr.Groups[0].Label, tr.Groups[1].Label)
	}
	if got := len(tr.Lines()); got != 3 { // collapsed: headers only
		t.Fatalf("lines collapsed = %d", got)
	}
	tr.Groups[0].Open = true
	if got := len(tr.Lines()); got != 5 {
		t.Fatalf("lines with one open group = %d", got)
	}
}

func TestToggleGroupAndItem(t *testing.T) {
	tr := sample()
	tr.Toggle(Line{0, -1}) // whole project
	if keys, size := tr.Selected(); len(keys) != 2 || size != 30 || tr.State(0) != "x" {
		t.Fatalf("group select: %v %d %s", keys, size, tr.State(0))
	}
	tr.Toggle(Line{0, 1})
	if tr.State(0) != "-" {
		t.Fatalf("partial state = %q", tr.State(0))
	}
	tr.Toggle(Line{0, -1}) // partial -> all
	if tr.State(0) != "x" {
		t.Fatal("header on partial group should select all")
	}
	tr.Toggle(Line{0, -1})
	if keys, _ := tr.Selected(); len(keys) != 0 {
		t.Fatal("header on full group should clear")
	}
}

func TestFilterScopesSelection(t *testing.T) {
	tr := sample()
	tr.Filter = "keyword"
	lines := tr.Lines()
	if len(lines) != 2 || lines[1].Item != 0 { // seo header + its matching item (auto-expanded)
		t.Fatalf("filtered lines: %+v", lines)
	}
	tr.ToggleAll()
	if keys, _ := tr.Selected(); len(keys) != 1 || keys[0] != "cc:3" {
		t.Fatalf("toggle-all under filter selected %v", keys)
	}
	tr.Filter = "rignexus" // matches group label: both items
	tr.Toggle(Line{0, -1})
	if keys, _ := tr.Selected(); len(keys) != 3 {
		t.Fatalf("after second filter %v", keys)
	}
}
