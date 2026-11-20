# SessionBridge

Go CLI + terminal UI (Bubble Tea) that backs up and restores local chat state for Claude Desktop, Claude Code and Antigravity (App, IDE, CLI) on **Windows 11 and Omarchy (Arch Linux)**. The owner dual-boots and loses conversations when switching OS. The core promises are: never overwrite a newer thread, and restore each conversation into the project folder the user picks.

Formerly `chatvault` (renamed and moved here 2026-11-20). See `README.md` for usage and the safety model, and `phase0/PHASE0.md` for the Omarchy runbook.

## Commands

```powershell
go test ./...
go vet ./...
go build -trimpath -ldflags "-s -w" -o dist\sessionbridge.exe ./cmd/sessionbridge
$env:GOOS='linux'; go build -trimpath -ldflags "-s -w" -o dist\sessionbridge-linux-amd64 ./cmd/sessionbridge; Remove-Item Env:GOOS
```

Pure Go, no C compiler (`modernc.org/sqlite`), so both binaries build from Windows.

## Do not change

- `archive.Format = "chatvault/1"` and `redact.Marker = "<chatvault:redacted>"` are written inside existing archives. Renaming them breaks the backups in `C:\Users\DEW\sessionbridge-backups`.
- Backup must never write into app folders. SQLite is read via `VACUUM INTO`: on copies when the app is closed, read-only when it is running.
- Secrets never go into archives: the `profile.Sensitive` files, redacted JSON keys, and the redacted `state.vscdb` rows. Restore puts the target machine's own values back.
- Restore never deletes. Replaced files go to `.sessionbridge-prerestore-<ts>/` next to the app's data. Older ones are named `.chatvault-prerestore-*`; `restore.Leftovers` lists both.

## Restore rules (internal/restore)

- **Whole profiles:** same OS only. Takes a full safety backup, then makes the selected files exactly match the archive.
- **Selected sessions:** either OS. Only adds or updates. No full safety backup (quarantine covers it).
- `shouldReplace`: keeps the live file if it is more than 2s newer. For SQLite, the later of `.db` and `-wal` counts.
- A kept Antigravity conversation also keeps its live row in `conversation_summaries.db`. Rows are upserted in one transaction per DB.
- Running apps are checked before planning and again right before the swap.
- Path rewriting (`internal/pathmap`):
  - `Targets[sessionKey]` (the folder the user picked) relocates paths under the session's `ProjectPath`.
  - Other paths go through the config `pathmap`. Unmapped paths are kept, with a warning.
  - Claude Code transcripts move to `projects/<ProjectDir(new cwd)>/`, rewriting only the top-level `cwd`/`relocatedCwd`/`trackingPath` fields.
  - Conversation `.db`/`.pb` contents are never rewritten.
- The archive's recorded root path is used only on the same OS and inside the home folder.

## Verified facts (Windows, 2026-11-20)

- Claude Desktop is an MSIX install. Its data is in `%LOCALAPPDATA%\Claude-Data\claude_pzs8sxrjxfjjc` (not `%APPDATA%\Claude`). `config.json` there holds OAuth token caches, so it is never archived.
- `~/.claude/settings.json` holds `env.ANTHROPIC_API_KEY`, which is redacted.
- Antigravity 2.33 conversations are per-UUID SQLite `.db` files plus older encrypted `.pb` files. Its index is `conversation_summaries.db`, and it rebuilds the search index itself on startup.
- The IDE's index is `%APPDATA%\Antigravity IDE\User\globalStorage\state.vscdb` (nested protobuf): backup and restore only, no merge.
- Quitting Antigravity from the tray can leave an orphaned `sidecar_sdk` process. Restore correctly refuses while it runs; the user ends it manually.

## Open / unverified

- Nothing has run on Omarchy yet: Linux paths, process detection, the TUI in a real Omarchy terminal. Run `phase0/PHASE0.md` Q1–Q3, Q5 there.
- Whether Antigravity on Linux opens a `.db`/`.pb` conversation copied from Windows (Q2/Q3) decides whether cross-OS Antigravity restore really works.
- No live restore of Claude Desktop or Claude Code has been run. Claude Desktop hosted the dev session, so it could not be closed.
- Moving a conversation to a different project folder rewrites only paths under its original project folder; other absolute paths need a `pathmap` entry.
- `phase0/` (Python spike) duplicates the path rules. Delete it after the Omarchy run.
- The newer-copy check uses file times only, so a wrong clock on one OS can pick the wrong copy; the replaced file stays in quarantine.
