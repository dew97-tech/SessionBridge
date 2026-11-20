package match

import "testing"

func TestMatch(t *testing.T) {
	cases := []struct {
		pat, rel string
		want     bool
	}{
		{"brain/**", "brain/a/b/c.jsonl", true},
		{"brain/**", "brain", true},
		{"brain/**", "brainx/a", false},
		{"conversations/*.db", "conversations/x.db", true},
		{"conversations/*.db", "conversations/sub/x.db", false},
		{"**/*-wal", "a/b/x.db-wal", true},
		{"**/*-wal", "x.db-wal", true},
		{"**/*.bak-*", "conversations/x.db.bak-20261118_213417", true},
		{"claude-code-sessions/**/local_*.json", "claude-code-sessions/a/b/local_1.json", true},
		{"settings.json", "settings.json", true},
		{"settings.json", "x/settings.json", false},
		{"Local Storage/**", "Local Storage/leveldb/000005.ldb", true},
	}
	for _, c := range cases {
		if got := Match(c.pat, c.rel); got != c.want {
			t.Errorf("Match(%q, %q) = %v, want %v", c.pat, c.rel, got, c.want)
		}
	}
}
