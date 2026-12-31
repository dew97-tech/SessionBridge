# Cross-OS & Multi-Device Conversation Migration Runbook

This runbook shows how to move AI coding conversations (**Claude Desktop**, **Claude Code**, and **Antigravity App / IDE / CLI**) across machines using SessionBridge, including two common setups:

1. **Cross-OS Migration:** Omarchy / Arch Linux ↔ Windows 11 (same project, different OS roots).
2. **Same-OS Different-Folder Migration:** Omarchy Device A ↔ Omarchy Device B (same Linux OS, different folder name or directory layout — for example `/home/david/Documents/projects/SessionBridge` vs `/home/david/work/session-bridge`).

> **Core safety rules**
> - Restores **never overwrite newer live conversations** under the default `Smart` conflict policy.
> - Replaced files are moved aside into `.sessionbridge-prerestore-*` quarantine folders and can be reversed in one click from **History & Undo**.
> - Cross-OS restores and different-folder relocations **must restore Selected Sessions**, not whole app profiles. Whole-profile restore is same-OS and same-path only.

---

## Which Workflow Should You Use?

| Your Situation | Recommended Method | How Paths Map on Target |
|---|---|---|
| **Omarchy Linux ↔ Windows 11** (recurring workflow) | **Server sync** + shared `PathMap` | Automatic via `PathMap` prefix pairs (`windows` ↔ `linux`); first time can also pick folders in **Restore chats → Destinations** and click **Save as matching folder** |
| **Omarchy Linux ↔ Windows 11** (one-time or offline) | Local `.tar.zst` archive (USB / shared drive) + **Restore** wizard | Pick target folders in **Step 3: Destinations** (or `--to FOLDER` on CLI) |
| **Omarchy Linux A ↔ Omarchy Linux B** (different project folder name) | **Restore → Selected Sessions → Destinations** (or CLI `--session ... --to ...`) | **Manual per-project folder selection** (`Same Project` batch button) or `--to FOLDER`; **do not rely on blind Sync pull alone** when Linux paths differ |
| **Omarchy Linux A ↔ Omarchy Linux B** (identical paths or symlink) | **Server sync** (**Home → Sync now** or `sessionbridge sync --yes`) | Direct same-path match |

---

## Prerequisites (Do Once Per Machine)

1. **Install or build SessionBridge on both devices** (from the repo root):
   - **On Linux (Omarchy / Arch):**
     ```sh
     go build -trimpath -ldflags "-s -w" -o dist/sessionbridge ./cmd/sessionbridge
     ./dist/sessionbridge install-desktop
     ```
   - **Cross-compile for Windows 11 (from Linux) or build directly on Windows:**
     ```sh
     CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o dist/sessionbridge.exe ./cmd/sessionbridge
     ```
2. **Initialize app folders on the destination machine:**
   - Open **Claude Desktop**, **Claude Code**, and/or **Antigravity** once so their local data folders exist (`~/.config/...`, `~/.claude`, `~/.gemini/...`, or Windows `%APPDATA%` / `%USERPROFILE%\...`).
   - **Important for Antigravity:** Open your target project folder once in Antigravity on the destination machine so Antigravity generates a workspace entry for that folder. When restoring, SessionBridge links the imported conversation to that matching workspace automatically.
3. **Your server over SFTP (if syncing):**
   - Open **Your server** in the Desktop UI (`sessionbridge`), fill in Host/IP, Port (`22`), Username, SSH Key (or password), and Remote Folder (for example `/home/deploy/sessionbridge-backups`), then click **Test Connection**. The setup window on **Home** asks for the same details.
   - Turn on encryption with the **same passphrase on every computer**. See [Encryption & server safety](#encryption--server-safety).
   - Check that the sidebar shows **Server online**.

---

## Runbook 1: Omarchy Linux ↔ Windows 11 (Cross-OS Same Project)

### Phase A — Back Up & Upload from Source Machine

Using the **Desktop UI** (apps do **not** need to be closed for backups):

1. Open SessionBridge (`./dist/sessionbridge`).
2. **Option 1: upload everything that is not on your server yet.** On **Home**, click **Sync now**. It also brings in newer chats from the server.
3. **Option 2: back up chosen chats, or keep a local archive.** On **Back up chats**:
   - Tick the projects or conversations you want (the bar under the list shows `N sessions selected`).
   - Under **Destination & Options**, turn on **Upload to your server** and **Check the backup**. You can also give the backup a **Name**.
   - Click **Create Backup Archive**.

**CLI equivalent:**
```sh
# List sessions to grab exact keys (optional)
sessionbridge sessions

# Snapshot specific sessions and upload to your server
sessionbridge backup --session claude-code:sess1,antigravity:sess2 --verify --upload

# Or push all unsynced/newer local sessions in one command
sessionbridge sync --push-only --yes
```

> **Moving by USB or dual-boot drive instead of VPC?**
> Copy the `.tar.zst` archive (and optional `.tar.zst.manifest.json` sidecar) from `~/sessionbridge-backups` (Linux) or `%USERPROFILE%\sessionbridge-backups` (Windows). If reading a Windows NTFS drive from Linux, turn off Windows **Fast Startup** first so Linux doesn't mount the drive read-only.

---

### Phase B — Set Up Cross-OS Folder Mapping (`PathMap`)

SessionBridge uses `pathmap` (`windows` ↔ `linux` prefix pairs, **longest matching prefix wins**) to rewrite workspace paths, Claude Code transcript slugs (`~/.claude/projects/...`), Claude Desktop Code-tab cards, and Antigravity metadata.

- **Parent-folder mapping (recommended if your folder layout mirrors across OSes):**
  Map `D:\Work` ↔ `/home/david/Documents/projects` so every repo inside maps automatically (e.g. `D:\Work\SessionBridge` ↔ `/home/david/Documents/projects/SessionBridge`).
- **Exact project mapping (recommended if project folder names differ across OSes):**
  Map `C:\Users\david\dev\sb-win` ↔ `/home/david/Documents/projects/SessionBridge`.

**In the Desktop UI:**
1. Open **Settings** → **Windows ↔ Linux matching folders** (`PathMap`).
2. Add your Windows folder and matching Linux folder, then click **Save Settings**.
3. If using your server, click **Share with your server** in **Settings** (`sessionbridge pathmap sync`) to merge `PathMap` entries between your Linux and Windows machines through it.

**Or in JSON (`~/.config/sessionbridge/config.json` on Linux, `%APPDATA%\sessionbridge\config.json` on Windows):**
```json
{
  "pathmap": [
    {
      "windows": "C:\\Users\\david\\dev\\SessionBridge",
      "linux": "/home/david/Documents/projects/SessionBridge"
    },
    {
      "windows": "D:\\Projects",
      "linux": "/home/david/Documents/projects"
    }
  ]
}
```

---

### Phase C — Restore on the Destination OS

1. **Close all owning AI apps completely** on the destination machine:
   - Check the top-bar chip shows **`All apps closed`** (green), or run `sessionbridge doctor` on CLI.
   - For **Claude Desktop**: quit from the system tray icon too.
   - For **Antigravity**: close IDE/App and ensure no lingering `sidecar_sdk` process remains (`pkill sidecar_sdk` on Linux, or End Task in Task Manager on Windows).
2. Switch to **Restore chats**:
   - Choose **Your server** or **Local Archives** (for a copied `.tar.zst`).
   - Click the chevron (`>`) on any archive row to inspect its **Device / OS**, **Created timestamp**, and **grouped Tool · Project conversation headlines** before downloading or opening.
   - Click **Download & Open** (VPC) or **Open →** (Local).
3. **Step 2 (`Sessions`):** Check the conversations you want on this machine, then click **Map Project Folders →**.
4. **Step 3 (`Destinations` — Project Folder Mapping):**
   - Any session matched by `PathMap` is pre-filled automatically.
   - For any blank or different project folder, click **Browse** (or type the target path).
   - Use **Same Project** to copy that folder across all selected conversations from the same source project in one click.
   - Click **Save as matching folder** on the row so future syncs map this project automatically across Windows ↔ Linux.
   - Leave **Conflict policy** on **Smart (Semantic Newest + Turn Guardrail)**.
   - Click **Pre-flight & Dry Run →**.
5. **Step 4 (`Pre-flight & Apply`):**
   - Confirm pre-flight checks show zero running apps and writable targets.
   - Review the **Dry-Run Plan** (notice newer live copies are automatically kept safe), then click **Apply Restore**.

**CLI equivalent (one project folder on destination OS):**
```sh
# 1. Sync shared PathMap from your server (if using VPC)
sessionbridge pathmap sync

# 2. Dry run first (no --yes) to verify exact destination rewrite
sessionbridge restore ~/sessionbridge-backups/2026-11-29_12-00_omarchy-linux_full-profiles_3fa9c1.tar.zst \
  --session claude-code:sess1,antigravity:sess2 \
  --to "C:\Users\david\dev\SessionBridge"

# 3. Apply after closing owning apps
sessionbridge restore ~/sessionbridge-backups/2026-11-29_12-00_omarchy-linux_full-profiles_3fa9c1.tar.zst \
  --session claude-code:sess1,antigravity:sess2 \
  --to "C:\Users\david\dev\SessionBridge" \
  --yes
```

**Fast recurring sync (after `PathMap` is saved):**
Once all your project folders exist in `PathMap`, future cross-OS syncs only need:
- Desktop GUI: **Home** → **Sync now**
- CLI: `sessionbridge sync --pull-only --yes`

---

## Runbook 2: Omarchy Device A → Omarchy Device B (Same OS, Different Folder Name)

When migrating between two Linux (Omarchy) machines where the **same repo lives under a slightly different folder name** — for example:
- **Omarchy Laptop:** `/home/david/Documents/projects/SessionBridge`
- **Omarchy Workstation:** `/home/david/code/session-bridge-app`

### Why This Case Needs Explicit Target Selection

In SessionBridge's restore engine:
- `PathMap` only converts **Windows ↔ Linux** paths. On **same-OS (`linux` → `linux`)**, `DefaultTarget` preserves the original source path (`/home/david/Documents/projects/SessionBridge`).
- **However**, when restoring **Selected Sessions** with an explicit target folder, SessionBridge runs `pathmap.Relocate(oldProjectPath, newTargetPath, "linux", ...)`, rewriting every project-root reference safely on the **same OS** as well!

> **Important rules for same-OS different-folder migration:**
> - **Do** use **Restore → Selected Sessions → Step 3: Destinations** (or CLI `--session ... --to /new/path`).
> - **Do not** use whole-profile restore (`--profile`) — whole-profile mode mirrors source paths literally.
> - **Do not** rely on one-click **Sync now** if the destination directory differs from the source Linux path (Sync pulls use `DefaultTarget`, which would write back under `/home/david/Documents/projects/SessionBridge` unless that path is mapped via a symlink).

### Step-by-Step Procedure (Omarchy A → Omarchy B)

1. **On Omarchy Device A:** Back up the conversations for that project locally or upload to your server (same as Phase A above).
2. **On Omarchy Device B:**
   - Ensure the renamed project directory already exists (e.g., `/home/david/code/session-bridge-app`), and open it once in Antigravity if migrating Antigravity sessions.
   - Quit Claude / Antigravity completely (`All apps closed` green chip).
3. In SessionBridge Desktop UI on **Device B** → **Restore chats**:
   - Open your archive from **Your server** (`Download & Open`) or **Local Archives** (`Open →`).
   - **Step 2 (`Sessions`):** Select all conversations belonging to `/home/david/Documents/projects/SessionBridge` (you can filter by project name in the search box), then click **Map Project Folders →**.
   - **Step 3 (`Destinations`):**
     - On the first row, click **Browse** and choose `/home/david/code/session-bridge-app`.
     - Click **Same Project** in the **Batch** column to fill `/home/david/code/session-bridge-app` across every conversation from that source project at once.
     - Click **Pre-flight & Dry Run →**.
   - **Step 4 (`Pre-flight & Apply`):** Verify dry-run shows the relocated paths cleanly, then click **Apply Restore**.

**CLI equivalent:**
```sh
# Pull archive from your server (or point to local .tar.zst) and relocate to renamed Linux folder
sessionbridge restore remote:sessionbridge-laptop-linux-20261129T120034Z.tar.zst \
  --session claude-code:sess1,claude-code:sess2,antigravity:sess3 \
  --to /home/david/code/session-bridge-app \
  --yes
```

> **Tip for Frequent Two-Device Omarchy Sync:**
> If you switch between two Omarchy machines daily and want hands-free **Sync now** without re-picking the destination folder every time, create a symlink on Device B matching Device A's path (assuming parent directory exists):
> ```sh
> mkdir -p /home/david/Documents/projects
> ln -s /home/david/code/session-bridge-app /home/david/Documents/projects/SessionBridge
> ```
> Then both Linux machines resolve the same logical project path, and one-click **Sync now** works seamlessly.

### What Gets Rewritten Per Tool During Relocation

| Tool | Rewritten Automatically to Your Target Folder |
|---|---|
| **Claude Code** | Transcripts placed under `~/.claude/projects/<new-slug>/`, `cwd` fields, and matching `file://` URIs rewritten inside the transcript JSONL |
| **Claude Desktop** | Code-tab / workspace session path metadata updated to target path |
| **Antigravity (App / IDE / CLI)** | Protobuf workspace URI and `state.vscdb` / index summary workspace binding matched to target folder's `projectId` |
| **Secondary Paths** | Any unrelated file path mentioned mid-chat is left untouched across OSes (reported cleanly as a non-fatal warning) or translated via `PathMap` if mapped |

---

## Encryption & Server Safety

Encryption is set per computer, under **Your server → Encrypt archives**. The first-run setup window ticks it for a new server. It stays unticked when the server already holds only unencrypted backups, so an existing setup keeps working.

| Topic | What happens |
|---|---|
| **What is encrypted** | The archive and its index file (`.manifest.json`: chat titles, project paths, computer name). Archive file names, which include the computer name and any backup name you type, and `shared-pathmap.json` (folder pairs) stay readable on the server. |
| **Same passphrase everywhere** | A computer with a different passphrase cannot read the backups. **Home** then shows how many it cannot open. |
| **Update every computer** | Builds from before 2026-12-23 cannot read an encrypted index file, so they do not see those chats as synced. Update both computers before syncing. |
| **Turning encryption on later** | The next sync uploads this computer's chats again, encrypted. Old unencrypted backups stay on the server until you delete them. |
| **Unencrypted backups while encryption is on** | Sync skips them and says so. **Download & Open** asks you to confirm; the CLI needs `--allow-plain`. Continue only for backups you made yourself. |
| **Server identity** | The first connection stores the server's key in `known_hosts`, in the SessionBridge config folder. If the key later differs, SessionBridge refuses to log in. After rebuilding a server, remove its line from that file. |
| **Chat files only** | Restoring selected chats refuses an archive that lists anything else, such as `settings.json` or scripts. |
| **Secrets** | Keys, tokens and passwords in app settings are replaced by a marker, and this computer's own values are put back on restore. `.env` files are never saved. A secret under a harmless name with an unusual format can still be missed. |

---

## Verification, Cleanup & Rollback

### 1. Verify Inside Your AI Tools
Launch Claude Code (`cd /target/project && claude --continue` / `--resume`), Claude Desktop, or open the target folder in Antigravity IDE/App and verify the conversation thread appears with intact message history.

### 2. Undo a Mistake Immediately (`Rollback`)
If anything looks wrong after restoring:
1. Close the AI apps completely.
2. Go to **History & Undo** → **Restores you can undo** → click **Undo…** on the most recent restore entry (or run `sessionbridge rollback --yes`).
3. SessionBridge restores every replaced file and SQLite database snapshot from `.sessionbridge-prerestore-*` quarantine.

### 3. Manage Archives & Logs Safely
- **Delete Archives:** On **Restore chats → Local Archives**, an **`On server`** badge marks archives that also exist on your server. Clicking **Delete** gives you **`Delete Local Only`** (keeps the server copy) or **`Delete here and on server`** (removes both) while leaving all live conversations untouched.
- **Clear Log:** On **History & Undo → Operation Log**, click **Clear Log** to truncate `history.jsonl` without affecting backups, live sessions, or rollback journals.

---

## Troubleshooting

| Symptom | Likely Cause & Fix |
|---|---|
| **Pre-flight fails: "close these apps before restoring"** | Quit system tray icons too. For Antigravity, check `pkill sidecar_sdk` (Linux) or Task Manager → End Task on `sidecar_sdk.exe` / `antigravity` (Windows). |
| **Sync skipped a conversation with `Needs PathMap`** | No `PathMap` rule matched that source OS path. Either add the pair in **Settings** (**Share with your server**), or restore via **Restore chats → Your server** and pick the folder in **Step 3: Destinations**. |
| **Restored Antigravity conversation doesn't appear under the project** | Open the target project folder once inside Antigravity on the destination machine before restoring so its workspace `projectId` exists in `state.vscdb`, then re-run restore (`Prefer Archive` if needed). |
| **Older copy kept instead of newer Windows/Linux edit** | Dual-boot clock drift: Windows defaults to local-time hardware RTC while Linux defaults to UTC. Align clock settings (`timedatectl set-local-rtc 1` on Linux or Windows Registry `RealTimeIsUniversal`), then re-restore with `Prefer Archive` (`--on-conflict prefer-archive`). |
| **Linux mounts Windows NTFS drive read-only** | Windows **Fast Startup** hibernated the filesystem. Boot Windows and turn off Fast Startup (or `Restart` instead of `Shut down`) before copying local archives. |
| **"Your server's identity changed"** | You rebuilt the server or its SSH keys: remove its line from `known_hosts` in the SessionBridge config folder. If you did not, stop and check the server first. |
| **"This server backup is not encrypted"** | Encryption is on and the backup is plain. If you made it, confirm in the app or add `--allow-plain`. |
| **"which is not a chat file, so it may have been tampered with"** | The archive lists files that do not belong to a chat. Nothing was changed. Use another backup. |
| **"N server backups can't be read with this computer's passphrase"** | Enter the passphrase used on your other computer under **Your server**. |
