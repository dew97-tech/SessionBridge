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

Browser test of the main flows and an accessibility scan (needs Node with Playwright; the scan needs axe-core): `go test -tags browser -run TestBrowser ./internal/gui`. CI runs it in `.github/workflows/test.yml`.

Google Drive tests run against `internal/googletest`. `TestRealGoogle` (build tag `google`) checks Google itself and needs a person: see `docs/google-cloud-setup.md`.

Pure Go, no C compiler (`modernc.org/sqlite`), so both binaries build from Windows.

## Do not change

- `archive.Format = "chatvault/1"` and `redact.Marker = "<chatvault:redacted>"` are written inside existing archives. Renaming them breaks existing backups.
- Backup must never write into app folders. SQLite is read via `VACUUM INTO`: on copies when the app is closed, read-only when it is running.
- Secrets never go into archives: the `profile.Sensitive` files, `.env` files (`profile.IsEnvFile`), secret JSON strings (by key name or by value, `internal/redact`), and the redacted `state.vscdb` rows. Restore puts the target machine's own values back. Ordinary `env` values such as `EDITOR` are kept on purpose.
- Archives, sidecars and server uploads are `0600`; folders SessionBridge creates are `0700`. Existing folders keep their mode.
- Restore never deletes. Replaced files go to `.sessionbridge-prerestore-<ts>/` next to the app's data. Older ones are named `.chatvault-prerestore-*`; `restore.Leftovers` lists both.

## Restore & Sync rules (internal/restore, internal/remote, internal/config)

- **Whole profiles:** same OS only. Takes a full safety backup, then makes the selected files exactly match the archive.
- **Selected sessions:** either OS. Only adds or updates. No full safety backup (quarantine covers it). Only chat files are accepted (`isSessionFile` in `restore.go`); extend it when `internal/catalog` adds a new kind of session file.
- **Transcript length** is counted from the archive itself while planning (`countTranscripts`), never trusted from the manifest, so the length guard also covers old archives.
- **Restored files keep the archived modification time**, also after path rewriting. Sync compares those times.
- **Changed on both computers:** sync keeps the longer local chat and records it in `state.json` (`sync_conflicts`). `ResolveConflict` (`internal/app/conflict.go`, `sessionbridge resolve KEY local|server`, Compare on Home) settles it.
- **Deleting:** with `Keep` (the desktop app's default) files move next to the app's data like replaced files and a `kind: "delete"` journal undoes it, putting index rows back one by one, never a whole database. Without it the delete is permanent and needs `DELETE` typed. `state.json` `deleted` stops sync from bringing the same copy back.
- **Clock:** `TestConnection` compares this computer's clock with the server's through a probe file. Sync warns beyond 2 minutes (`clockTolerance`).
- **Conflict policies (`internal/restore/conflict.go`):** `smart` (default: SHA-256 identical skip + semantic UTC timestamp + turn/step-count guardrail), `keep-newer`, `keep-richer`, `skip-existing`, `prefer-archive`.
- A kept Antigravity conversation also keeps its live row in `conversation_summaries.db`. Rows are upserted in one transaction per DB, and `DBSnapshots` are restored in reverse if a later DB or swap fails.
- **Rollback (`internal/restore/rollback.go`):** `restore-<ts>.journal.json` tracks moves, newly added files, and `db_snapshots` for `sessionbridge rollback`. `db_snapshots.keys` lists the conversations the restore changed; undo puts back only those index entries, never the whole file. A finished undo renames the journal to `.undone`, so it runs once.
- **Backup names** end in a random id (`archiveName`). Uploads replace a file of the same name, and two computers can share a host name.
- **Unreadable chats:** a chat whose conversation file cannot be staged is left out of the archive and reported (`BackupSummary.Unreadable`). `SessionEntry.HasChat` makes sync and retention ignore entries without a conversation, which older versions wrote.
- **Partial sync failures:** `RunSync` goes on past a failed archive and counts `failed_sessions`; it returns an error only when nothing was synced. A Claude Code chat restores without its Claude Desktop entry when that app is not on this computer.
- **`state.json`:** change it only through `Service.updateState` (`config.UpdateState`), which re-reads the file under an operating-system lock on `state.lock` (never deleted). Other SessionBridge processes write it too.
- **Shared folder mapping:** `config.json` `pathmap_base` holds both sides as of the last sync, so `mergeSharedPathMap` can carry edits and removals. Without a base for that place (server or Drive folder, `pathMapServer`) it only adds.
- **Project memory** keys contain the project folder name; `localKey` translates them between systems when comparing with the server.
- Running apps are checked before planning (`Preflight`) and again right before the swap.
- **Secrets (`secrets.json`, `0600`):** holds `remote_password`, `remote_key_passphrase`, and `archive_passphrase` for HostTier VPC SFTP sync (`internal/remote`). Never archived and never returned in plaintext over the GUI API.
- **Storage:** `internal/app` talks to `remote.Store` only: `remote.Client` (SFTP) or `gdrive.Client`. Ask `RemoteConfig.Configured()`, `Encrypts()` and `Place()`, never `Host != ""`.
- **Google Drive (`internal/gdrive`, `internal/googleauth`, design in `docs/google-drive-design.md`):**
  - Only the `drive.file` scope. One OAuth client ID forever: another one cannot see existing backups. Never commit the client.
  - Always encrypted, passphrase of at least 12 characters. Nothing readable goes into file names or `appProperties`.
  - The encrypted index pins the archive's hash and goes up last. No index means unfinished: hidden, and trashed after 24 hours.
  - Files are created with IDs chosen beforehand, so a repeated request cannot make a duplicate. Removing means the Drive trash, never a permanent delete.
  - The refresh token lives in the keyring, or in `secrets.json` where there is none. Access tokens stay in memory. Neither goes into logs, history, job events or API answers.
  - A different Google account is refused until the user disconnects. Revoking signs out all of the user's computers, so only "Everywhere" does it.
- **Server encryption (`internal/remote`):** with `remote.encrypt` on, the archive and its `.manifest.json` are both encrypted (same file names, so old plain sidecars still read), and so is `shared-pathmap.json`. `ErrPlainArchive` blocks plain archives unless the caller allows them; sync skips them and re-uploads local chats encrypted.
- **Host keys:** a server known under any key type must present a recorded key; `known_hosts` read errors stop the connection.
- **GUI launch:** the browser gets a one-time `?launch=` link. The lasting token goes only into the cookie and page, never on a command line (`--no-open` prints it for automation).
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

## Desktop UI design

- Read `.interface-design/system.md` before changing `internal/gui/static`. Element ids in `index.html` are the contract with `app.js`.
- Third-party design skills live in `.claude/skills/`; sources and licences are in `.claude/skills-licenses/`.

## Open / unverified

- Google Drive has not run against Google itself yet; the owner still has to create the Google client.
- Nothing has run on Omarchy yet: Linux paths, process detection, the TUI in a real Omarchy terminal. Run `phase0/PHASE0.md` Q1–Q3, Q5 there.
- Whether Antigravity on Linux opens a `.db`/`.pb` conversation copied from Windows (Q2/Q3) decides whether cross-OS Antigravity restore really works.
- No live restore of Claude Desktop or Claude Code has been run. Claude Desktop hosted the dev session, so it could not be closed.
- Moving a conversation to a different project folder rewrites only paths under its original project folder; other absolute paths need a `pathmap` entry.
- `phase0/` (Python spike) duplicates the path rules. Delete it after the Omarchy run.
- The newer-copy check uses file times, so a wrong clock on one OS can pick the wrong copy unless it is shorter. Sync warns about the clock but does not stop; the replaced file stays in quarantine.
- Reading and comparing chats covers Claude Code. For Antigravity it only reads the `transcript_full.jsonl` log, whose assistant `source` value is a guess, and says so when there is none.

@AGENTS.md
