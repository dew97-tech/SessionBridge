# SessionBridge

Back up and restore the local state of **Claude Desktop**, **Claude Code** and **Antigravity**
(App, IDE, CLI) on Windows 11 and Linux. Single static Go binary, no CGO.

Formerly `chatvault`. Archives made under that name still restore.

Status: **Phase 1**. Discovery, backup, verify, list, and same-OS clean restore. Cross-OS merge
and the TUI are Phase 2, waiting on the Omarchy results in [phase0/PHASE0.md](phase0/PHASE0.md).

## Build

```sh
go test ./...
go build -trimpath -ldflags "-s -w" -o dist/sessionbridge.exe ./cmd/sessionbridge                          # Windows
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o dist/sessionbridge-linux-amd64 ./cmd/sessionbridge
```

## Use

```sh
sessionbridge discover                       # roots, file counts, versions, which apps are running
sessionbridge backup [--profile a,b] [--optional] [--dest DIR]
sessionbridge list
sessionbridge verify ARCHIVE
sessionbridge restore ARCHIVE [--profile a,b]          # prints the plan
sessionbridge restore ARCHIVE [--profile a,b] --yes    # applies it
```

Profiles: `claude-desktop`, `claude-code`, `antigravity`, `antigravity-ide`, `antigravity-cli`.
Config is optional: `%APPDATA%\sessionbridge\config.json` / `~/.config/sessionbridge/config.json`:

```json
{ "dest": "D:\\Sync\\chatvault", "optional": false,
  "overrides": { "claude-desktop.data": "/home/david/.config/Claude" },
  "pathmap": [ { "windows": "G:\\Office Work Kandari", "linux": "/home/david/Documents/office-works" } ] }
```

`pathmap` makes it possible to restore across OSes. It works for selected sessions only, never whole-profile clean restores. Claude Code transcripts move to the project folder for the mapped working directory, with their top-level `cwd` keys rewritten. Code-tab cards and Antigravity `workspace_uris` are rewritten too. Conversation `.db`/`.pb` contents are copied as-is. A session restored from the other OS is kept, not overwritten, when the copy already on this machine is more than 2 seconds newer.

## Safety model

- **Backup never writes to app folders.** If an app is closed, its SQLite files and their `-wal`/`-shm` are copied to a temp dir and snapshotted there. If it's running, `VACUUM INTO` runs from a read-only connection, which is consistent under SQLite's own locking. LevelDB stores are skipped while their app runs. A JSONL file being appended to is cut at its last complete line.
- **Secrets stay on the machine.**
  - Files that are never archived: `config.json` (Claude OAuth token cache), `.credentials.json`, `oauth_creds.json`, `Cookies`, `Local State`, device IDs.
  - String values under secret-looking keys in `settings.json` / MCP configs are replaced with `<chatvault:redacted>`.
  - Matching `state.vscdb` rows are deleted, then the file is VACUUMed so the values don't survive in free pages.
  - Restore puts the **target machine's own** values back. Where the target has none, the placeholder is dropped.
- **Archives** are `tar.zst`, with `manifest.json` as the first entry. The manifest records host, OS, versions, per-file sha256, SQLite schema fingerprints, counts, and what was redacted or skipped. Archives are written as `.partial` and then renamed. A copy of the manifest sits next to each archive.
- **Restore**:
  - Same-OS only.
  - Refuses while the app runs, and also refuses if the process list can't be read.
  - Takes a full safety backup first (`<dest>/pre-restore/`).
  - Verifies every checksum while extracting to staging, before anything live changes.
  - Then moves replaced or removed files, including SQLite sidecars, into `.sessionbridge-prerestore-<ts>/` next to the root. Nothing is deleted, and every move is undone if a later one fails.
  - Files outside the profile's selection (binaries, caches, `*.bak-*`) are never touched.

## Layout

| Package | Role |
|---|---|
| `internal/profile` | per-app roots, include/optional/exclude globs, process ownership, redaction rules |
| `internal/sqlitesnap` | WAL-safe snapshots, schema fingerprints (same algorithm as `phase0/cv0.py`), row redaction |
| `internal/redact` | JSON secret redaction and restore |
| `internal/archive` | tar.zst + manifest, checksum-verified extraction, path traversal checks |
| `internal/backup`, `internal/restore` | the two engines |
| `internal/proc` | process list with full exe paths (Toolhelp32 on Windows, `/proc` on Linux) |
