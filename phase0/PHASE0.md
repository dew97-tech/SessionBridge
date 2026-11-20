# chatvault — Phase 0 spike runbook

Goal: answer the open questions in the table below before writing Phase 1 (Go). Everything here uses
`cv0.py` (Python 3.9+, standard library only). Mutating commands are dry runs unless you pass `--yes`,
refuse while the affected app is running, and write a journal so `rollback` can undo them.

## Questions to answer

| # | Question | How | Result |
|---|---|---|---|
| Q1 | Where do Claude Desktop and Antigravity keep data on Omarchy? Which versions? | `discover` on Linux | |
| Q2 | Does Antigravity on Linux open a **.db** conversation copied from Windows? | import-probe → open the app | |
| Q3 | Does it open a legacy **.pb** conversation copied from Windows (encrypted, entropy 8.0)? | same | |
| Q4 | Does Antigravity rebuild the search index for a conversation that has no index rows? | `fts-drop` (Windows) and/or import with `--fts skip` (Linux) → `check` | **Windows: yes, on startup, no search needed.** Dropped 3 rows for `bf6e4160`, launched the app, 90 s later 3 rows were back and the total was 94, same as before (`out/check-windows-20261120T141022Z.json`). Only 23 of 43 conversations are indexed at all, so the app chooses what to index. Linux import with `--fts skip` still to confirm. |
| Q5 | Does the Linux Code tab list and **resume** a Windows session after `cwd` is rewritten? | import-probe → open the Code tab → send one message | |
| Q6 | Do the apps rewrite the imported files (step_count, `lastActivityAt`, `relocated` lines)? | `check` → `modified_by_app` | |
| Q7 | Where is the conversation index for `~/.gemini/antigravity-ide`? It has 63 conversations but no `conversation_summaries.db` | look manually | **Found (Windows).** It's in `%APPDATA%\Antigravity IDE\User\globalStorage\state.vscdb`, a VS Code-style `ItemTable`, under key `antigravityUnifiedStateSync.trajectorySummaries` (89 KB). The value is base64 → protobuf, and each entry holds a second base64 protobuf containing workspace URIs (`g:` ×208, `g%3A` ×12). It lists 15 of the 63 conversations: all 9 `.db` and 6 `.pb`. The other 48 older `.pb` files aren't listed. Last IDE activity was around 2026-09-11. **Implication:** rewriting paths in the IDE means editing nested length-prefixed protobuf, which is much harder than the App's SQL rows, so **treat the IDE as backup/restore only, no merge**, unless you still use it. Linux path is probably `~/.config/Antigravity IDE/User/globalStorage/state.vscdb` (unverified). Also: `~/.gemini/antigravity-cli/conversation_summaries.db` is a third index, with 56 rows (`app_data_dir` = `antigravity`, `antigravity-cli`) and a different schema, `uv3:eec2a19c5aaa580b`. |

## Already done on Windows (2026-11-20)

- `discover` → `out/discover-windows-20261120T135721Z.json`
  - Claude Desktop 6.6395.0.0 (MSIX), data root `%LOCALAPPDATA%\Claude-Data\claude_pzs8sxrjxfjjc`
  - 21 Code-tab sessions (16 with a Windows cwd, **5 with a `/home/...` cwd**), 2 Cowork sessions, 113 Claude Code transcripts
  - Antigravity 2.32.2: 31 `.db` + 10 `.pb` conversations, all `.db` files share schema `uv1:1ad6f0e49dbb913b`; summary DB `uv3:5678a6340dd27912`
  - Workspace URIs are stored as `file:///g:` (71) **and** `file:///g%3A` (53), plus 1 `file:///home` and 1 `file:///C:`
  - Leftovers from earlier manual attempts: `~/.gemini/antigravity-backup/` (2026-05-20), and `*.bak-20261118_*` next to 9 conversations and the summary DB
- `export-probe` → `out/bundle-windows-20261120T135748Z/` (2.5 MB, 24 files, sha256 in `manifest.json`)
  - AG `.db` probe: `bf6e4160-…` "Implementing CSV Registration Workflow" (3 search-index rows)
  - AG `.pb` probe: `b26b82c9-…` "Super User Logging Implementation" (2 search-index rows)
  - Code-tab probe: `local_5ad17686-…`, cwd `G:\Office Work Kandari\RigNexus Laravel`
- Tests: `python -m unittest test_cv0` (16 pass). A sandboxed end-to-end run (fake HOME, simulated Linux target) of import → check → rollback and fts-drop → rollback passed and restored the baseline exactly.

## Steps

### Windows (optional, now): Q4 control run — Antigravity closed

```powershell
python cv0.py fts-drop --id bf6e4160-0ba0-4a72-bf72-226d2bf9a807          # dry run
python cv0.py fts-drop --id bf6e4160-0ba0-4a72-bf72-226d2bf9a807 --yes
# open Antigravity, wait ~1 min, search for "CSV Registration", close Antigravity
python cv0.py check --journal out\journal-windows-<ts>.json                  # reindexed: true/false
python cv0.py rollback --journal out\journal-windows-<ts>.json --yes         # puts the rows back if the app didn't
```

### Move the kit to Omarchy

Copy the whole `phase0/` folder, including `out/bundle-windows-*`, by USB, Syncthing, or a shared NTFS
drive. If you use a shared NTFS drive, turn off Windows Fast Startup first, or Linux mounts it read-only.
The bundle contains private conversations: don't put it in a public repo.

### Omarchy

```bash
python --version || sudo pacman -S python
cd phase0
python cv0.py discover                                     # Q1: paste the summary into the table
cp pathmap.example.json pathmap.json && $EDITOR pathmap.json   # make the linux side match real dirs
```

Open Antigravity and the Claude Desktop Code tab once each, so their data dirs exist. Then **close both**.

```bash
B=out/bundle-windows-20261120T135748Z
python cv0.py import-probe --bundle $B --map pathmap.json             # dry run: check paths and warnings
python cv0.py import-probe --bundle $B --map pathmap.json --yes       # default: summary row inserted, index rows NOT inserted
```

- If you're running this from a Claude Code terminal session, add `--allow-running`. Claude Desktop itself must still be closed.
- If the Code-tab org dir is ambiguous, the dry run lists the options for `--claude-org-dir`.

Then:
1. Open Antigravity. Are both probe titles listed (Q2, Q3)? Do they open, and render steps/artifacts? Search for "CSV Registration" (Q4). Close Antigravity.
2. Open Claude Desktop → Code tab. Is "RigNexus" listed? Open it, check the history shows, send "hi" (Q5). Close it.
3. `python cv0.py check --journal out/journal-linux-<ts>.json` (Q4, Q6). Note any errors shown in the apps.
4. Optional second pass with `--fts insert` after a rollback, to compare.
5. `python cv0.py rollback --journal out/journal-linux-<ts>.json --yes` removes everything the import added.

Bring `out/discover-linux-*.json` and `out/check-linux-*.json` back. Those two files plus the notes in the table decide the Phase 1 design.

## What each result changes

- **Q2 no:** merging Antigravity across OSes is not viable at file level. Fall back to same-OS backup/restore only, plus a read-only export of `brain/*/transcript_full.jsonl`.
- **Q3 no:** legacy `.pb` files stay per-OS. The merge copies only `.db` conversations and warns about `.pb`.
- **Q4 no:** the merger must write search-index rows itself. They're derivable from the source's index rows, as `--fts insert` does.
- **Q5 no:** check whether `relocatedCwd` / `relocated` lines are needed, or whether only the transcript (`~/.claude/projects`) should be merged and the Code-tab JSON left out.
