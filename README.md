# SessionBridge

Back up, restore and sync the local chat history of **Claude Desktop**, **Claude Code** and **Antigravity** (App, IDE, CLI) between computers, including **Windows 11 ⇄ Linux** dual-boot setups.

These apps keep conversations in local folders. Reinstall the OS, switch to the other OS, or move to a new machine and the history is gone. SessionBridge copies it to an archive, your Google Drive or your own server, and puts each conversation back into the project folder you choose.

**Guarantees**

- Never silently overwrites a newer or longer conversation.
- Restore never deletes: replaced files are moved aside and can be undone.
- Known login files, `.env` files, and recognizable tokens and API keys in app settings are left out of archives.

## Features

- **Desktop app** whose Home screen shows which chats need to move between this computer and your backup storage, with one *Sync now* button. Backup, restore, history/undo and settings each have their own page. Eight themes, including one that matches your system.
- **Terminal UI** (Bubble Tea) and a full **CLI** for scripting.
- **Google Drive**, no server needed: sign in, pick a folder, done. Backups are encrypted before they leave your computer, and the app sees only its own files in your Drive.
- **Or sync through your own server** over SFTP, with encryption recommended at setup (Argon2id + ChaCha20-Poly1305).
- **Search inside chats**, choose which chats to sync, and undo a delete from History.
- **Read and compare**: open a Claude Code chat before restoring or deleting it, and see where two copies differ when a chat changed on both computers.
- **Cross-OS restore**: project paths inside conversations are rewritten to the matching folder on the other OS.
- **Automatic sync** every 30 minutes (systemd timer / Task Scheduler) that asks in a desktop popup before uploading.
- **In-app updates** from GitHub `main` and one-click relaunch.

## Supported apps

| App | Saved | Windows location | Linux location |
|---|---|---|---|
| Claude Desktop | Code-tab and Cowork sessions, config | `%LOCALAPPDATA%\Claude-Data\claude_*` | `~/.config/Claude` |
| Claude Code | Transcripts, history, settings, `CLAUDE.md`, agents, commands, skills | `~\.claude` | `~/.claude` |
| Antigravity App / IDE / CLI | Conversations, summaries index, brain artifacts, IDE `state.vscdb` | `~\.gemini\antigravity*` | `~/.gemini/antigravity*` |

Ordinary claude.ai chats live on Anthropic's servers and are not touched.

## Stack

- **Go 1.27.5+**, single static binary, no C compiler (`modernc.org/sqlite`)
- Desktop UI: embedded HTTP server + vanilla HTML/CSS/JS in a Chromium app window
- Terminal UI: Bubble Tea / Lip Gloss
- Archives: `tar.zst` with a SHA-256 manifest
- Sync: Google Drive (REST, `x/oauth2`, system keyring) or SFTP (`pkg/sftp`, `x/crypto/ssh`)

## Install

Requires [Go](https://go.dev/dl/) 1.27.5+ and Git.

```sh
git clone https://github.com/dew97-tech/SessionBridge.git
cd SessionBridge
go run ./cmd/sessionbridge update   # builds and installs, adds the app launcher
```

This installs one copy to `~/.local/bin/sessionbridge` (Windows: `%LOCALAPPDATA%\SessionBridge\sessionbridge.exe`) that the launcher, automatic sync and updates all use.

## Usage

```sh
sessionbridge            # desktop app (default)
sessionbridge --tui      # terminal UI
```

First launch asks where to keep your chats: Google Drive (sign in and pick a folder) or your own server (address, username, password). It then sets a backup passphrase. Use the same passphrase on every computer. After that, **Sync now** uploads your changed chats and brings in newer ones from your other computers.

### CLI

| Command | Purpose |
|---|---|
| `drive connect \| status \| folders \| mkdir NAME \| use FOLDER \| passphrase [--generate] \| disconnect [--everywhere]` | Keep backups in your Google Drive |
| `sync [--yes] [--confirm] [--push-only\|--pull-only]` | Sync with your backup storage (dry run without `--yes`) |
| `resolve KEY local\|server` | Pick a copy of a chat that changed on two computers |
| `backup [--profile a,b \| --session k1,k2] [--upload]` | Create an archive |
| `restore ARCHIVE [--session k1,k2 --to FOLDER] [--yes]` | Restore (plan only without `--yes`). `remote:NAME` restores from Google Drive or your server. |
| `remote test \| ls \| push ARCHIVE \| pull NAME` | Work with your backup storage directly |
| `rollback [JOURNAL] [--yes]` | Undo a restore |
| `sessions` · `list` · `verify ARCHIVE` · `history` | Inspect sessions, archives and past runs |
| `autosync status \| install [--every 30m] \| uninstall` | Manage automatic sync |
| `update [--check]` · `version` | Update from GitHub `main`, show the build |
| `doctor` | Check folders, running apps and server connection |

Run `sessionbridge --help` for every flag.

## Configuration

| File | Contents |
|---|---|
| `~/.config/sessionbridge/config.json` (Windows: `%APPDATA%\sessionbridge\`) | Settings below |
| `secrets.json` (same folder, mode `0600`) | Server password, key passphrase, archive passphrase. Never archived or sent to the UI. The Google sign-in is in the system keyring, and here only where there is none. |
| `google-client.json` (same folder, optional) | Your own Google client, for builds without one: see [Google Cloud setup](docs/google-cloud-setup.md). Use the same on every computer. |

```json
{
  "dest": "/home/me/sessionbridge-backups",
  "on_conflict": "smart",
  "overrides": { "claude-desktop.data": "/custom/path" },
  "pathmap": [{ "windows": "D:\\Work", "linux": "/home/me/work" }],
  "remote": { "host": "203.0.113.10", "port": 22, "user": "deploy", "remote_dir": "sessionbridge-backups", "encrypt": true, "keep_last": 15 }
}
```

| Key | Meaning |
|---|---|
| `dest` | Local archive folder |
| `on_conflict` | `smart` (default), `keep-newer`, `keep-richer`, `skip-existing`, `prefer-archive` |
| `overrides` | Custom app folder, as `"<profile>.<root>"` |
| `pathmap` | Matching folders between Windows and Linux, used for cross-OS restore. Sync shares them, including edits and removals. |
| `remote.protocol` | `sftp` (default) or `gdrive`. The app and `sessionbridge drive use` set it. |
| `remote.encrypt` | Encrypt uploads with the passphrase in `secrets.json`. While on, unencrypted server backups are skipped by sync and need `--allow-plain` or a confirmation to open. |
| `remote.keep_last` | Server retention. An older archive is only removed when every chat in it has a newer copy elsewhere. |

## Safety model

- Backups never write into app folders; SQLite databases are copied with `VACUUM INTO`.
- Restore refuses while the target app is running and re-checks right before swapping files.
- Every file is checksum-verified before it is placed; replaced files go to `.sessionbridge-prerestore-<time>/`.
- Each restore writes an undo journal (`sessionbridge rollback`).
- Sync skips apps that are open and uploads only changed chats.
- Restoring selected chats writes chat files only; an archive that lists anything else is refused.
- Archives are readable only by your user account. With encryption on, chat titles and paths are unreadable on the server too. In Google Drive encryption is always on.
- Google Drive: the app asks only for access to files it makes itself. The passphrase never leaves your computers, and nobody can recover it. Deleted backups go to the Drive trash.
- A server whose SSH key changes is refused until you remove its line from `known_hosts`.

## Updating

**Check for updates** in the app (or `sessionbridge update`) compares your build with GitHub `main`:

- **Git clone:** refuses if the clone is not on `main`, has local changes, or is not the official repository; otherwise pulls and rebuilds. Only the clone the app was built from (or sits inside) is used, never the folder you start it in.
- **No clone:** downloads the matching binary from the rolling `latest` release and verifies its checksum. Each release carries a signed record that GitHub built it from this repository; check a download with `gh attestation verify FILE --repo dew97-tech/SessionBridge`. The updater itself does not check that record yet. `.github/workflows/release.yml` rebuilds it on every push to `main`.

## Development

```sh
go vet ./...
go test ./...
go test -tags browser -run TestBrowser ./internal/gui   # main flows in a real browser; needs Node + Playwright
go build -trimpath -ldflags "-s -w" -o dist/sessionbridge ./cmd/sessionbridge
GOOS=windows go build -trimpath -ldflags "-s -w" -o dist/sessionbridge.exe ./cmd/sessionbridge
```

| Package | Role |
|---|---|
| `cmd/sessionbridge` | CLI entry point |
| `internal/app` | Shared service: sync, backup, restore, history, automatic sync |
| `internal/gui`, `internal/tui` | Desktop UI (embedded web assets) and terminal UI |
| `internal/backup`, `internal/restore` | Backup engine; restore with preflight, conflict rules and rollback |
| `internal/remote` | Storage interface, SFTP transport, retention, archive encryption |
| `internal/gdrive`, `internal/googleauth` | Google Drive storage and sign-in |
| `internal/update` | Self-update from git or GitHub releases |
| `internal/catalog`, `internal/profile` | Session discovery and per-app folder rules |
| `internal/archive`, `internal/sqlitesnap`, `internal/redact`, `internal/pathmap` | Archive format, SQLite snapshots, secret redaction, path rewriting |

More: [Cross-OS migration runbook](docs/cross-os-migration-runbook.md) · [Google Drive design](docs/google-drive-design.md) · contributor notes in [`CLAUDE.md`](CLAUDE.md).

## Status

Tested on Windows 11 and Omarchy (Arch Linux). Not yet verified: Google Drive against Google itself (so far only against a stand-in), the Windows confirmation popup and self-update, and opening Antigravity conversations copied across OSes.
