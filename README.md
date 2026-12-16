# SessionBridge

Back up, restore, and sync the local chat history of **Claude Desktop**, **Claude Code** and **Antigravity**
(App, IDE and CLI) on **Windows 11** and **Linux** (built for Omarchy / Arch). It is a single pure-Go binary
with no installer and no external runtime dependencies, featuring **both a Desktop GUI and a Bubble Tea Terminal UI** (switchable anytime with one toggle) plus direct **HostTier VPC SFTP sync**.

**Why it exists:** these apps keep your conversations in local folders. Reinstall Windows, or dual-boot
into Linux, and the history is gone. SessionBridge saves it into an archive and puts it back, on the
same machine or on the other OS, into the project folder you choose.

Two promises:

1. **It never overwrites a newer conversation.** If the copy on your machine was changed after the backup, it is kept.
2. **Backups and restores never delete anything.** Whatever a restore replaces is moved aside into `.sessionbridge-prerestore-*` quarantine, not removed. (Explicit session deletion is opt-in and gated behind a two-step warning + `DELETE` confirmation.)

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

On Linux the folders are the matching ones under `~/.config`, `~/.claude`, and `~/.gemini`. If a location differs on your machine, set it under `overrides` in the config file.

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
sessionbridge            # opens the Desktop UI (default)
sessionbridge --tui      # opens the Bubble Tea Terminal UI
sessionbridge install-desktop   # adds SessionBridge to Omarchy launcher / Windows Start Menu
```

You can switch seamlessly between **Desktop UI ⇄ Terminal UI** anytime via the top-bar button in the Desktop UI or by pressing `g` in the Terminal UI.

- **Desktop UI:** Includes **Sessions & Back up**, the 4-step **Restore** wizard (with expandable archive previews, **Batch Project Destination Mapping**, **`On VPS`** indicators, and safe Local vs Local+VPS archive deletion), **HostTier VPC (SFTP)** sync (plain-English **Sync…** modal supporting selected or all unsynced uploads), **History & Rollback** (with **Clear Log**), and **Paths & Presets**, plus live running-app lock telemetry and Dark/Light themes.
- **Migration Runbook:** See [docs/cross-os-migration-runbook.md](docs/cross-os-migration-runbook.md) for step-by-step guides covering **Omarchy Linux ↔ Windows 11** and **same-OS different-folder** migrations.
- **Safe Session Deletion:** Selecting one or more sessions highlights the checked rows, turns row `Delete` actions crimson, and reveals **`Delete Selected (N)`** in the action dock. Both single-row and batch deletion refuse if owning apps are running and enforce a two-step confirmation (Warning 1 metadata dossier -> Warning 2 irreversible quarantine-bypass check requiring typing `DELETE`).

### Terminal UI Keys

| Key | Action |
|---|---|
| `↑` `↓` / `j` `k`, `PgUp` `PgDn` | move / scroll confirm & result boxes |
| `space` / `x` | tick a session, or a whole project on its row |
| `enter` / `→` `←` | open or close a project |
| `a` | tick everything visible, or clear |
| `0`–`5` | filter by app (`0` all, `1` Desktop, `2` Code, `3` Antigravity, `4` IDE, `5` CLI) |
| `s` / `m` | cycle sort (Newest/Largest/Name) · toggle Sessions vs Whole Profiles |
| `/` | filter by title or project (`esc` clears) |
| `b` / `u` | back up locally · back up & upload to HostTier VPC |
| `D` | permanently delete highlighted session (2-step warning + `DELETE` confirmation) |
| `v` / `L` `R` | (Restore archives) verify SHA-256 · switch Local vs HostTier VPC |
| `p` / `A` / `s` / `c` | (Restore destinations) apply to same project · apply to all · save to `pathmap` · cycle conflict policy |
| `g` | switch to Desktop GUI |
| `tab` / `shift+tab` | switch tabs (Back up · Restore · History · Paths & VPC) |
| `q` / `ctrl+c` | quit |

Mouse works too: click a row to tick it, click a project name to open it, scroll with the wheel.

## Command line

```sh
sessionbridge [--gui | --tui] [--no-open] [--listen ADDR]  # launch Desktop UI (default) or Terminal UI
sessionbridge discover [--json]                             # what exists on this machine, which apps are running
sessionbridge sessions [--profile a,b] [--json]             # every session with its key
sessionbridge delete-session KEY [--yes]                    # permanently delete one local session (dry run without --yes)
sessionbridge backup   [--profile a,b | --session k1,k2] [--optional] [--dest DIR] [--verify] [--upload]
sessionbridge list     [--dest DIR]                         # archives, verification status, and leftovers
sessionbridge verify   ARCHIVE                              # re-check every checksum
sessionbridge restore  ARCHIVE [--profile a,b | --session k1,k2 [--to FOLDER]] [--on-conflict POLICY] [--yes]
sessionbridge rollback [JOURNAL] [--yes]                    # undo a restore from its journal
sessionbridge clean    [--older-than 7d] [--yes]            # prune old quarantine folders and pre-restore archives
sessionbridge history  [--limit 30]                         # show operation history
sessionbridge doctor                                        # check OS, roots, running processes, and HostTier VPC
sessionbridge run      PRESET                               # run a named preset from config.json
sessionbridge sync     [--yes] [--confirm] [--push-only] [--pull-only]  # pull newer VPC sessions & push only changed ones; --confirm asks in a desktop popup first
sessionbridge pathmap  sync                                 # merge Windows <-> Linux PathMap with HostTier VPC
sessionbridge autosync status | install [--every 30m] | uninstall  # background timer: asks in a popup, then uploads changed sessions
sessionbridge remote   test | ls | push ARCHIVE | pull REMOTE_NAME
sessionbridge install-desktop                               # register desktop launcher entry
sessionbridge update [--check]                              # get the latest main: git pull + build, or download the latest release
sessionbridge version                                       # this build's version and commit
```

## Updating and relaunching

The app opens on **Home**: one status line, one **Sync now** button, and the chats on this computer. First-time users get a short **Set up your server** guide (address, username, password, Test). Everything else lives under **Advanced**.

- **Check for updates** (sidebar, under the version) looks at GitHub `main` only when you click it. If a newer build exists, **Update & relaunch** appears in the top bar.
  - From a git clone: it refuses (and says why) unless the clone is on `main` with no unsaved changes, then runs `git pull --ff-only` and `go build`.
  - Without a clone: it downloads `sessionbridge-<os>-<arch>` from the rolling `latest` GitHub Release and checks it against `checksums.txt`. `.github/workflows/release.yml` rebuilds that release on every push to `main`.
- Updates install one copy, `~/.local/bin/sessionbridge` (Windows: `%LOCALAPPDATA%\SessionBridge\sessionbridge.exe`), and re-point the app launcher and background auto-sync to it.
- **Settings → App → Relaunch** restarts the app in a fresh window on the same screen.
- First install on a new machine with Go: clone the repo on `main`, then run `go run ./cmd/sessionbridge update`.

Conflict policies (`--on-conflict`): `smart` (default: SHA-256 identical skip + semantic UTC timestamp + turn/step guardrail), `keep-newer`, `keep-richer`, `skip-existing`, `prefer-archive`.

## HostTier VPC Sync (SFTP)

Configure your HostTier KVM VPC IP, SSH port (`22`), username, and password (or SSH key) in the **HostTier VPC** view of the Desktop UI (stored locally in `secrets.json` mode `0600`—never archived). Optional Argon2id + ChaCha20-Poly1305 encryption (`*.tar.zst.enc`) protects archives at rest on your shared VPC folder.

Profiles: `claude-desktop`, `claude-code`, `antigravity`, `antigravity-ide`, `antigravity-cli`.

- `sync` skips pulling sessions for an app that is running (and says so) instead of failing; everything else still syncs. Close the app and sync again to include it.
- VPS retention (`keep latest N`) only deletes an older archive when every session in it has an equal-or-newer copy in a kept archive, so one OS's pushes never evict the other OS's only copy.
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

## Moving to the other OS (or another Linux device with different folder names)

> Full step-by-step guide (GUI + CLI + troubleshooting): [Cross-OS & Multi-Device Migration Runbook](docs/cross-os-migration-runbook.md).

1. On the source device: back up and optionally upload via **HostTier VPC** (**Upload to HostTier VPC** or **Sync…**), or run `sessionbridge backup --upload` / `sessionbridge sync --push-only --yes`.
2. If moving offline instead of VPS: copy the `.tar.zst` file across (USB stick or shared drive). If you share an NTFS drive with Linux, turn off Windows Fast Startup first or Linux mounts it read-only.
3. On the destination device: open each app once so its data folders exist (and open the target folder once in Antigravity so its workspace exists), then **close the apps**.
4. Run `sessionbridge`, open **Restore**, expand/open your archive from **Local Archives** or **HostTier VPC**, pick the sessions to move, and choose the target project folder in **Step 3: Destinations** (or pass `--session ... --to FOLDER` on CLI).

Cross-OS restore and different-folder relocations only handle **selected sessions**, never whole profiles. SessionBridge rewrites the
project paths inside each conversation to the folder you picked: Claude Code transcripts are moved to the
matching `projects/` folder and their working directory is updated, Claude Desktop Code-tab cards and
Antigravity workspace entries are rewritten too. The contents of Antigravity conversation files are copied
unchanged.

- **Omarchy ↔ Windows 11:** Add pairs in `pathmap` (or click **Save PathMap** in Step 3 and **Sync PathMap** across devices) so recurring **Sync…** runs map paths automatically.
- **Omarchy A ↔ Omarchy B (same OS, different folder name):** Always restore via **Selected Sessions → Destinations** (**Same Project** batch button) or `--session ... --to /new/folder` (or link the paths with `ln -s`).

Paths other than the project folder (for example a file the conversation once mentioned) are kept as they
were and reported as warnings. To map them automatically across Windows ↔ Linux, add a `pathmap` entry (below).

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

Tested across **Windows 11** and **Linux (Omarchy / Arch)** with the Desktop GUI, Bubble Tea Terminal UI, cross-OS session restore & path remapping, HostTier VPC SFTP sync (with optional archive encryption), rollback journals, and two-step session deletion.

Archives written under the project's earlier name, `chatvault`, still verify and restore. The `chatvault/1` archive format string is intentionally unchanged.

## Development

```sh
go vet ./...
go test ./...
```

| Package | Role |
|---|---|
| `cmd/sessionbridge` | the command-line entry point |
| `internal/app` | shared orchestration service, friendly errors, batch/single deletion, presets, and history |
| `internal/config` | JSON configuration, state/recents, paths, and process lock acquisition |
| `internal/gui` | embedded Desktop UI server (`http`/`sse`, native folder picker, `static/` UI assets) |
| `internal/tui` | the terminal UI (Bubble Tea) |
| `internal/remote` | HostTier VPC SFTP transport and Argon2id + ChaCha20-Poly1305 archive encryption |
| `internal/progress` | shared backup/restore/verify/transfer progress events |
| `internal/profile` | per-app folders, include/exclude rules, process ownership, what is redacted |
| `internal/catalog` | lists individual sessions for the UI and `--session` |
| `internal/backup`, `internal/restore` | backup engine and pre-flight/conflict/rollback restore engines |
| `internal/archive` | `tar.zst` archives and manifests, checksum-checked extraction |
| `internal/sqlitesnap` | safe SQLite snapshots and row-level edits (pure Go, no C compiler) |
| `internal/redact` | secret redaction and restore for JSON files |
| `internal/pathmap` | path conversion between Windows and Linux |
| `internal/proc` | finds running app processes |

`CLAUDE.md` holds the working notes and rules for contributors (including the things that must not be renamed).
