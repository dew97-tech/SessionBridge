package backup

import (
	"testing"
	"time"

	"sessionbridge/internal/archive"
)

func TestArchiveName(t *testing.T) {
	at := time.Date(2026, 12, 18, 14, 30, 5, 0, time.Local)
	cases := []struct {
		m    archive.Manifest
		want string
	}{
		{archive.Manifest{}, "2026-12-18_14-30_omarchy-linux_full-profiles"},
		{archive.Manifest{Note: "pre-restore"}, "2026-12-18_14-30_omarchy-linux_full-profiles_pre-restore"},
		{archive.Manifest{Partial: true, Sessions: make([]archive.SessionEntry, 12)}, "2026-12-18_14-30_omarchy-linux_12-chats"},
		{archive.Manifest{Partial: true, Sessions: make([]archive.SessionEntry, 1), Note: "Before reinstall!"}, "2026-12-18_14-30_omarchy-linux_1-chat_before-reinstall"},
	}
	for _, c := range cases {
		if got := archiveName(at, "Omarchy", "linux", &c.m); got != c.want {
			t.Errorf("archiveName(%+v) = %q, want %q", c.m.Note, got, c.want)
		}
	}
}
