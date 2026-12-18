# SessionBridge

Go CLI + Dual UI (Embedded Pure-Go Desktop GUI ⇄ Bubble Tea TUI toggle) that backs up, restores, and syncs local chat state for Claude Desktop, Claude Code and Antigravity (App, IDE, CLI) on **Windows 11 and Omarchy (Arch Linux)**. The owner dual-boots and loses conversations when switching OS. The core promises are: never overwrite a newer/richer thread silently, and restore each conversation into the project folder the user picks.

Formerly `chatvault` (renamed and moved here 2026-11-20). See `README.md` for usage and the safety model, and `phase0/PHASE0.md` for the Omarchy runbook.

## Commands

```powershell
go test ./...
go vet ./...
go build -trimpath -ldflags "-s -w" -o dist\sessionbridge.exe ./cmd/sessionbridge
$env:GOOS='linux'; go build -trimpath -ldflags "-s -w" -o dist\sessionbridge-linux-amd64 ./cmd/sessionbridge; Remove-Item Env:GOOS
```

Installed copy (what the launcher and auto-sync run): `go run ./cmd/sessionbridge update` from a clone on `main`, or build with `-ldflags "-s -w -X sessionbridge/internal/update.SourceDir=<clone>"` so the in-app updater can find the clone.

Pure Go, no C compiler (`modernc.org/sqlite`), so both binaries build from Windows.

## Do not change

- `archive.Format = "chatvault/1"` and `redact.Marker = "<chatvault:redacted>"` are written inside existing archives. Renaming them breaks existing backups.
- Backup must never write into app folders. SQLite is read via `VACUUM INTO`: on copies when the app is closed, read-only when it is running.
- Secrets never go into archives: the `profile.Sensitive` files, redacted JSON keys, and the redacted `state.vscdb` rows. Restore puts the target machine's own values back.
- Restore never deletes. Replaced files go to `.sessionbridge-prerestore-<ts>/` next to the app's data. Older ones are named `.chatvault-prerestore-*`; `restore.Leftovers` lists both.

## Restore & Sync rules (internal/restore, internal/remote, internal/config)

- **Whole profiles:** same OS only. Takes a full safety backup, then makes the selected files exactly match the archive.
- **Selected sessions:** either OS. Only adds or updates. No full safety backup (quarantine covers it).
- **Conflict policies (`internal/restore/conflict.go`):** `smart` (default: SHA-256 identical skip + semantic UTC timestamp + turn/step-count guardrail), `keep-newer`, `keep-richer`, `skip-existing`, `prefer-archive`.
- A kept Antigravity conversation also keeps its live row in `conversation_summaries.db`. Rows are upserted in one transaction per DB, and `DBSnapshots` are restored in reverse if a later DB or swap fails.
- **Rollback (`internal/restore/rollback.go`):** `restore-<ts>.journal.json` tracks moves, newly added files, and `db_snapshots` for `sessionbridge rollback`.
- Running apps are checked before planning (`Preflight`) and again right before the swap.
- **Secrets (`secrets.json`, `0600`):** holds `remote_password`, `remote_key_passphrase`, and `archive_passphrase` for HostTier VPC SFTP sync (`internal/remote`). Never archived and never returned in plaintext over the GUI API.
- Path rewriting (`internal/pathmap`):
  - `Targets[sessionKey]` (the folder the user picked) relocates paths under the session's `ProjectPath`.
  - Other paths go through the config `pathmap`. Unmapped paths are kept, with a warning.
  - Claude Code transcripts move to `projects/<ProjectDir(new cwd)>/`, rewriting only the top-level `cwd`/`relocatedCwd`/`trackingPath` fields.
  - Antigravity protobuf workspace URIs (`raw_summary` & `trajectory_metadata_blob`) are rewritten in `internal/pathmap/protobuf.go`.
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

## Agent skills

### Issue tracker

Issues and specs live in GitHub Issues for this repo (`gh` CLI). See `docs/agents/issue-tracker.md`.

### Triage labels

Default labels: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` and `docs/adr/` at the repo root. Both are created only when needed. `docs/` is excluded from git, so new files there need `git add -f`. See `docs/agents/domain.md`.

@AGENTS.md
