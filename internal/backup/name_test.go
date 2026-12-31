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
		{archive.Manifest{}, "2026-12-18_14-30_omarchy-linux_full-profiles_3fa9c1"},
		{archive.Manifest{Note: "pre-restore"}, "2026-12-18_14-30_omarchy-linux_full-profiles_pre-restore_3fa9c1"},
		{archive.Manifest{Partial: true, Sessions: make([]archive.SessionEntry, 12)}, "2026-12-18_14-30_omarchy-linux_12-chats_3fa9c1"},
		{archive.Manifest{Partial: true, Sessions: make([]archive.SessionEntry, 1), Note: "Before reinstall!"}, "2026-12-18_14-30_omarchy-linux_1-chat_before-reinstall_3fa9c1"},
	}
	for _, c := range cases {
		if got := archiveName(at, "Omarchy", "linux", "3fa9c1", &c.m); got != c.want {
			t.Errorf("archiveName(%+v) = %q, want %q", c.m.Note, got, c.want)
		}
	}
}
