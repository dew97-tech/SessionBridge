package tui

import (
	"sort"
	"strings"
	"time"
)

// Item is one selectable session row.
type Item struct {
	Key, Profile, Title, Project, Format string
	ProjectPath                          string // full folder, used as a restore destination choice
	PrimaryPath                          string // primary conversation file on disk
	MessageCount                         int
	Updated                              time.Time
	Size                                 int64
}

// Group is "<app> · <project>".
type Group struct {
	Label   string
	Profile string
	Items   []Item
	Open    bool
	latest  time.Time
}

// Line addresses a visible row: Item == -1 is the group header.
type Line struct{ Group, Item int }

// Tree is the selectable, filterable session list.
type Tree struct {
	Groups        []*Group
	Sel           map[string]bool
	Filter        string
	ProfileFilter string // empty = all profiles
	SortMode      string // "", "newest", "largest", "name"
}

var appNames = map[string]string{
	"claude-code": "Claude Code", "claude-desktop": "Claude Desktop", "antigravity": "Antigravity",
	"antigravity-ide": "Antigravity IDE", "antigravity-cli": "Antigravity CLI",
}

// AppName is the display name of a profile.
func AppName(profile string) string {
	if n, ok := appNames[profile]; ok {
		return n
	}
	return profile
}

// NewTree groups items by app and project; newest groups and items first.
func NewTree(items []Item) *Tree {
	t := &Tree{Sel: map[string]bool{}}
	idx := map[string]*Group{}
	for _, it := range items {
		label := AppName(it.Profile) + " · " + it.Project
		g, ok := idx[label]
		if !ok {
			g = &Group{Label: label, Profile: it.Profile}
			idx[label] = g
			t.Groups = append(t.Groups, g)
		}
		g.Items = append(g.Items, it)
		if it.Updated.After(g.latest) {
			g.latest = it.Updated
		}
	}
	t.Resort()
	return t
}

// Resort reorders groups and items according to SortMode.
func (t *Tree) Resort() {
	switch t.SortMode {
	case "largest":
		for _, g := range t.Groups {
			sort.SliceStable(g.Items, func(i, j int) bool { return g.Items[i].Size > g.Items[j].Size })
		}
		sort.SliceStable(t.Groups, func(i, j int) bool { return t.Groups[i].GroupSize() > t.Groups[j].GroupSize() })
	case "name":
		for _, g := range t.Groups {
			sort.SliceStable(g.Items, func(i, j int) bool {
				return strings.ToLower(g.Items[i].Title) < strings.ToLower(g.Items[j].Title)
			})
		}
		sort.SliceStable(t.Groups, func(i, j int) bool {
			return strings.ToLower(t.Groups[i].Label) < strings.ToLower(t.Groups[j].Label)
		})
	default:
		for _, g := range t.Groups {
			sort.SliceStable(g.Items, func(i, j int) bool { return g.Items[i].Updated.After(g.Items[j].Updated) })
		}
		sort.SliceStable(t.Groups, func(i, j int) bool { return t.Groups[i].latest.After(t.Groups[j].latest) })
	}
}

func (t *Tree) matches(g *Group, it Item) bool {
	if t.ProfileFilter != "" && it.Profile != t.ProfileFilter {
		return false
	}
	if t.Filter == "" {
		return true
	}
	f := strings.ToLower(t.Filter)
	return strings.Contains(strings.ToLower(it.Title), f) || strings.Contains(strings.ToLower(g.Label), f)
}

// Visible returns the items of group gi that pass the filter.
func (t *Tree) Visible(gi int) []int {
	var out []int
	for i, it := range t.Groups[gi].Items {
		if t.matches(t.Groups[gi], it) {
			out = append(out, i)
		}
	}
	return out
}

// Lines is the flattened visible list. A filter expands matching groups.
func (t *Tree) Lines() []Line {
	var out []Line
	for gi, g := range t.Groups {
		vis := t.Visible(gi)
		if len(vis) == 0 {
			continue
		}
		out = append(out, Line{gi, -1})
		if g.Open || t.Filter != "" {
			for _, i := range vis {
				out = append(out, Line{gi, i})
			}
		}
	}
	return out
}

// State is "x" (all visible items selected), "-" (some) or " " (none).
func (t *Tree) State(gi int) string {
	vis := t.Visible(gi)
	n := 0
	for _, i := range vis {
		if t.Sel[t.Groups[gi].Items[i].Key] {
			n++
		}
	}
	switch {
	case n == 0:
		return " "
	case n == len(vis):
		return "x"
	}
	return "-"
}

// Toggle flips one item, or a whole group (all visible items) on a header line.
func (t *Tree) Toggle(l Line) {
	g := t.Groups[l.Group]
	if l.Item >= 0 {
		k := g.Items[l.Item].Key
		t.set(k, !t.Sel[k])
		return
	}
	on := t.State(l.Group) != "x"
	for _, i := range t.Visible(l.Group) {
		t.set(g.Items[i].Key, on)
	}
}

// ToggleAll selects every visible item, or clears them if all are selected.
func (t *Tree) ToggleAll() {
	all := true
	for gi := range t.Groups {
		if len(t.Visible(gi)) > 0 && t.State(gi) != "x" {
			all = false
		}
	}
	for gi, g := range t.Groups {
		for _, i := range t.Visible(gi) {
			t.set(g.Items[i].Key, !all)
		}
	}
}

func (t *Tree) set(k string, on bool) {
	if on {
		t.Sel[k] = true
	} else {
		delete(t.Sel, k)
	}
}

// Selected returns selected keys in display order, their count and total size.
func (t *Tree) Selected() ([]string, int64) {
	var keys []string
	var size int64
	for _, g := range t.Groups {
		for _, it := range g.Items {
			if t.Sel[it.Key] {
				keys = append(keys, it.Key)
				size += it.Size
			}
		}
	}
	return keys, size
}

// Total sums the size of every session in the tree.
func (t *Tree) Total() int64 {
	var n int64
	for _, g := range t.Groups {
		n += g.GroupSize()
	}
	return n
}

// GroupSize sums a group's item sizes.
func (g *Group) GroupSize() int64 {
	var n int64
	for _, it := range g.Items {
		n += it.Size
	}
	return n
}
