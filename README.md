# SessionBridge

Back up and restore the local chat history of **Claude Desktop**, **Claude Code** and **Antigravity**
(App, IDE and CLI) on **Windows 11** and **Linux** (built for Omarchy / Arch). It is one small program
with no installer and no runtime to install, and it comes with a terminal UI.

**Why it exists:** these apps keep your conversations in local folders. Reinstall Windows, or dual-boot
into Linux, and the history is gone. SessionBridge saves it into an archive and puts it back, on the
same machine or on the other OS, into the project folder you choose.

Two promises:

1. **It never overwrites a newer conversation.** If the copy on your machine was changed after the backup, it is kept.
2. **It never deletes anything.** Whatever a restore replaces is moved aside, not removed.

```
  ╥╲▁▁▁▁▁▁╱╥   SessionBridge
  ║ ╲╷╷╷╷╱ ║   Claude · Claude Code · Antigravity
 ═╩════════╩═  Windows ⇄ Omarchy · restore never deletes
  Back up    Restore    C:\Users\you\sessionbridge-backups
 ● all apps closed

 ▸ [ ] Claude Code · MyProject                       3     4.1 MB
 ▾ [-] Antigravity · website                         2    12.0 MB
     [x] Fix checkout bug                 2026-11-20 14:02    5.2 MB
     [ ] Refactor router                  2026-11-19 09:40    6.8 MB

 ▰▰▰▰▱▱▱▱▱▱▱▱▱▱▱▱ 1 selected · 5.2 MB of 16.1 MB
 space select · enter open/close · a all · / filter · b back up · r rescan · tab restore · q quit
```

## What gets backed up

| App | What is saved | Where it lives (Windows) |
|---|---|---|
| Claude Desktop | Code-tab and Cowork sessions, desktop config. Ordinary claude.ai chats are stored on Anthropic's servers and are not touched. | `%LOCALAPPDATA%\Claude-Data\claude_*` (Store install) or `%APPDATA%\Claude` |
| Claude Code | Transcripts, history, settings, `CLAUDE.md`, plans, hooks, agents, commands, skills | `~\.claude` (or `$CLAUDE_CONFIG_DIR`) |
| Antigravity (App) | Conversations, the summaries index, brain artifacts, settings | `~\.gemini\antigravity` |
| Antigravity IDE | Same, plus the IDE's `state.vscdb` index | `~\.gemini\antigravity-ide`, `%APPDATA%\Antigravity IDE\User\globalStorage` |
| Antigravity CLI | Conversations and its summaries index | `~\.gemini\antigravity-cli` |

On Linux the folders are the matching ones under `~/.config`, `~/.claude` and `~/.gemini`. These Linux
locations have not been confirmed on a real machine yet (see [Status](#status)). If one is wrong, set it
under `overrides` in the config file.

**Never saved:** logins and tokens (`config.json`, `.credentials.json`, `oauth_creds.json`, cookies, device IDs),
binaries and caches. Secret-looking values inside settings files are replaced by a placeholder in the archive.

## Install

There are no prebuilt downloads yet. You build it once. You need [Go](https://go.dev/dl/) 1.27 or newer
and nothing else (no C compiler).

```sh
git clone https://github.com/dew97-tech/SessionBridge.git
cd SessionBridge

go build -trimpath -ldflags "-s -w" -o dist/sessionbridge.exe ./cmd/sessionbridge                              # Windows binary
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o dist/sessionbridge-linux-amd64 ./cmd/sessionbridge  # Linux binary
```

The Linux binary can be built from Windows. On Windows PowerShell, set the variable first:
`$env:GOOS='linux'; go build ...; Remove-Item Env:GOOS`.

Copy the binary wherever you like. It is a single file.

## Quick start

Close nothing for a backup. A backup is safe while the apps are open.

```sh
sessionbridge            # opens the terminal UI
```

**Back up** (Back up tab): move with the arrow keys, press `space` on a session (or on a whole project
row) to tick it, press `b`, then `y`. Archives go to `~/sessionbridge-backups` unless you change `dest`.

**Restore** (Restore tab): pick an archive and press `enter`, tick the sessions you want, press `r`.
A screen lists each conversation with the project folder it will be restored into. Press `enter` on a
row to pick another folder (a known project, or type a full path), then `r` to continue. Review the
plan and press `y`.

Before restoring, **close the apps**. That includes Antigravity's tray icon and any leftover
`sidecar_sdk` process: restore refuses to run while any of them is alive.

### Keys

| Key | Action |
|---|---|
| `↑` `↓` / `j` `k`, `PgUp` `PgDn`, `g` `G` | move |
| `space` / `x` | tick a session, or a whole project on its row |
| `enter` / `→` `←` | open or close a project |
| `a` | tick everything visible, or clear |
| `/` | filter by title or project (`esc` clears) |
| `b` | back up the ticked sessions |
| `r` | rescan (Back up tab) · restore the ticked sessions (Restore tab) |
| `tab` | switch Back up / Restore |
| `esc` | back (to the archive list from a restore) |
| `q` / `ctrl+c` | quit |

Mouse works too: click a row to tick it, click a project name to open it, scroll with the wheel.

## Command line

```sh
sessionbridge discover [--json]                      # what exists on this machine, which apps are running
sessionbridge sessions [--profile a,b] [--json]      # every session with its key
sessionbridge backup   [--profile a,b | --session k1,k2] [--optional] [--dest DIR]
sessionbridge list     [--dest DIR]                  # archives, and folders left by earlier restores
sessionbridge verify   ARCHIVE                       # re-check every checksum
sessionbridge restore  ARCHIVE [--profile a,b]                       # plan only
sessionbridge restore  ARCHIVE [--profile a,b] --yes                 # apply
sessionbridge restore  ARCHIVE --session k1,k2 [--to FOLDER] [--yes]
```

Profiles: `claude-desktop`, `claude-code`, `antigravity`, `antigravity-ide`, `antigravity-cli`.

- `restore` without `--yes` only prints the plan. Nothing changes until you add `--yes`.
- `--profile` restores **whole apps**. This is a clean restore: the selected files end up exactly as in the archive, after a full safety backup. It works on the **same OS only**.
- `--session` restores **only those conversations**, adding or updating, and works across OSes. `--to FOLDER` sends them all to one project folder.
- `--optional` also backs up large, rebuildable data (browser caches, recordings, MCP caches).

Example: save your Claude Code history, check it, and see what a restore would do.

```sh
sessionbridge backup --profile claude-code
sessionbridge list
sessionbridge verify ~/sessionbridge-backups/sessionbridge-myhost-windows-20261120T145552Z.tar.zst
sessionbridge restore ~/sessionbridge-backups/sessionbridge-myhost-windows-20261120T145552Z.tar.zst --profile claude-code
```

## Moving to the other OS

1. On the old OS: back up (the TUI or `sessionbridge backup`).
2. Copy the `.tar.zst` file across (USB stick, a synced folder, a shared drive).
   If you share an NTFS drive with Linux, turn off Windows Fast Startup first or Linux mounts it read-only.
3. On the new OS: open each app once so its data folders exist, then **close the apps**.
4. Run `sessionbridge`, open the Restore tab, pick the archive and the sessions, and choose a project folder for each one.

Cross-OS restore only handles **selected sessions**, never whole profiles. SessionBridge rewrites the
project paths inside each conversation to the folder you picked: Claude Code transcripts are moved to the
matching `projects/` folder and their working directory is updated, Claude Desktop Code-tab cards and
Antigravity workspace entries are rewritten too. The contents of Antigravity conversation files are copied
unchanged.

Paths other than the project folder (for example a file the conversation once mentioned) are kept as they
were and reported as warnings. To map them automatically, add a `pathmap` entry (below).

## Configuration

Optional. The file is `%APPDATA%\sessionbridge\config.json` on Windows and
`~/.config/sessionbridge/config.json` on Linux.

```json
{
  "dest": "D:\\Sync\\sessionbridge",
  "optional": false,
  "overrides": { "claude-desktop.data": "/home/me/.config/Claude" },
  "pathmap": [
    { "windows": "G:\\Office Work", "linux": "/home/me/Documents/office-work" }
  ]
}
```

| Key | Meaning |
|---|---|
| `dest` | where archives are written (default `~/sessionbridge-backups`) |
| `optional` | always include the optional data |
| `overrides` | use this folder for an app root, as `"<profile>.<root>"`. Roots: `data`, `home`, `state`. |
| `pathmap` | pairs of equivalent folders on each OS, used when restoring across OSes |

## How your data is protected

- **Backup never writes into an app's folders.** A closed app's databases are copied to a temp folder and snapshotted there. For a running app, SQLite's own `VACUUM INTO` is run from a read-only connection. Live log files are cut at the last complete line.
- **Secrets stay on the machine.** They are left out of archives. On restore, this machine's own values are put back in place; if it has none, the placeholder is dropped.
- **Restore checks before it changes anything.**
  - It refuses while the apps run, and checks again just before swapping files.
  - Every file is verified against its checksum in a staging folder first.
  - It keeps a live file that is more than 2 seconds newer than the archived copy (for databases the later of the database and its `-wal` file counts).
  - Replaced files are moved to a `.sessionbridge-prerestore-<timestamp>` folder next to the app's data. A failed step undoes the moves already made.
  - Whole-app restores take a full safety backup first, in `<dest>/pre-restore`.
- **Permissions:** staged files and quarantine folders are owner-only; a restored file keeps the permissions of the file it replaces (Linux).
- **Archives** are `tar.zst` files whose `manifest.json` lists every file with its checksum. `sessionbridge verify` checks them.

Disk space: `sessionbridge list` shows folders left by earlier restores. Delete one yourself once you are sure you no longer need what is in it.

## Troubleshooting

| Problem | Fix |
|---|---|
| "close these apps before restoring" | Quit the app completely, including the tray icon. For Antigravity, end any `sidecar_sdk` process in Task Manager / `pkill sidecar_sdk`. |
| "cannot verify apps are closed" | The process list could not be read. Restore will not guess. Run from a normal terminal and retry. |
| "no folder on this machine for …" | Pick a destination folder for that session in the UI, pass `--to`, or add a `pathmap` entry. |
| "the app's data folder was not found" | Open the app once on this machine, or set `overrides` in the config. |
| A conversation wasn't replaced | Its live copy was newer; the plan marks it `= keep live`. The archived copy was not used. |
| Wrong copy kept after changing OS | The newer-copy check compares file times, so a wrong system clock can fool it. The replaced file is still in the `.sessionbridge-prerestore-*` folder. |
| Archive shows "0 sessions" | It was made with a whole-app backup before session support. Restore it from the command line with `--profile`. |

## Status

Tested on Windows 11. **Nothing has run on Linux (Omarchy) yet**: the Linux folder locations, process
detection and the terminal UI on a real Linux terminal are unconfirmed, and so is whether Antigravity on
Linux opens a conversation copied from Windows. `phase0/PHASE0.md` is the checklist for that run.
Live restores of Claude Desktop and Claude Code into real data have not been exercised either, because
Claude Desktop cannot be closed while it hosts the session running them.

Archives written under the project's earlier name, `chatvault`, still verify and restore. The
`chatvault/1` archive format string is intentionally unchanged.

## Development

```sh
go vet ./...
go test ./...
```

| Package | Role |
|---|---|
| `cmd/sessionbridge` | the command-line entry point |
| `internal/tui` | the terminal UI (Bubble Tea) |
| `internal/profile` | per-app folders, include/exclude rules, process ownership, what is redacted |
| `internal/catalog` | lists individual sessions for the UI and `--session` |
| `internal/backup`, `internal/restore` | the two engines |
| `internal/archive` | `tar.zst` archives and manifests, checksum-checked extraction |
| `internal/sqlitesnap` | safe SQLite snapshots and row-level edits (pure Go, no C compiler) |
| `internal/redact` | secret redaction and restore for JSON files |
| `internal/pathmap` | path conversion between Windows and Linux |
| `internal/proc` | finds running app processes |

`CLAUDE.md` holds the working notes and rules for contributors (including the things that must not be renamed).
