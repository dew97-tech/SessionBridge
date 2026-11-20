#!/usr/bin/env python3
"""chatvault Phase 0 spike: discovery and cross-OS probes for Claude Desktop/Code and Antigravity.

Stdlib only (Python 3.9+). Commands:
  discover       read-only inventory of paths, formats, schemas, versions -> out/discover-<os>-<ts>.json
  export-probe   read-only: copy 1 Antigravity .db conversation, 1 legacy .pb conversation and
                 1 Claude Code-tab session (+ transcript) into a checksummed bundle
  import-probe   install a bundle on this OS with path remapping (dry-run unless --yes)
  fts-drop       remove one conversation's search-index rows to test whether Antigravity re-indexes
  check          inspect what the apps did with the probes after you opened them
  rollback       undo an import-probe / fts-drop using its journal

Every mutating command refuses while the affected app runs, prints its plan, needs --yes, and
writes a journal before each change. Bundles contain private conversation content: keep them local.
"""
from __future__ import annotations

import argparse
import base64
import collections
import glob
import hashlib
import json
import math
import os
import platform
import re
import shutil
import sqlite3
import subprocess
import sys
import tempfile
import time
from pathlib import Path
from urllib.parse import quote, unquote

IS_WIN = os.name == "nt"
OS = "windows" if IS_WIN else "linux"
HOME = Path.home()
OUT = Path(__file__).resolve().parent / "out"

# Files that hold sign-in material or OS-keyed encrypted data. Never read, never exported.
SENSITIVE = {
    "Cookies", "Cookies-journal", "Local State", "Login Data", "buddy-tokens.json", "ant-did",
    "ant-device-registry.json", "oauth_creds.json", "google_accounts.json", ".credentials.json",
}
# Top-level JSONL keys in Claude Code transcripts that hold absolute paths (verified on Windows).
TRANSCRIPT_PATH_KEYS = ("cwd", "relocatedCwd", "trackingPath")
WIN_ABS = re.compile(r"^[A-Za-z]:[\\/]")


# ---------------------------------------------------------------- small helpers
def now_tag() -> str:
    return time.strftime("%Y%m%dT%H%M%SZ", time.gmtime())


def sha256(path: Path) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def entropy(data: bytes) -> float:
    if not data:
        return 0.0
    n = len(data)
    return -sum(c / n * math.log2(c / n) for c in collections.Counter(data).values())


def dir_stats(path: Path) -> dict:
    files = size = 0
    for root, _dirs, names in os.walk(path):
        for name in names:
            try:
                size += (Path(root) / name).stat().st_size
                files += 1
            except OSError:
                pass
    return {"files": files, "mb": round(size / 1e6, 1)}


def write_json(path: Path, obj) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    tmp = path.with_suffix(path.suffix + ".tmp")
    tmp.write_text(json.dumps(obj, indent=2, default=str), encoding="utf-8")
    os.replace(tmp, path)


def env_path(var: str) -> Path | None:
    v = os.environ.get(var)
    return Path(v) if v else None


def dedupe(paths) -> list[Path]:
    seen, out = set(), []
    for p in paths:
        key = str(p).lower() if IS_WIN else str(p)
        if key not in seen:
            seen.add(key)
            out.append(p)
    return out


def run(cmd: list[str], timeout: int = 15) -> str:
    try:
        return subprocess.run(cmd, capture_output=True, text=True, timeout=timeout).stdout.strip()
    except (OSError, subprocess.TimeoutExpired):
        return ""


def b64ify(row: dict) -> dict:
    return {k: ({"__b64__": base64.b64encode(v).decode()} if isinstance(v, bytes) else v) for k, v in row.items()}


def unb64(row: dict) -> dict:
    return {k: (base64.b64decode(v["__b64__"]) if isinstance(v, dict) and "__b64__" in v else v) for k, v in row.items()}


# ---------------------------------------------------------------- process detection
PROC_RX = {
    "claude": re.compile(r"^claude(\.exe)?$", re.I),  # Desktop *and* Claude Code CLI
    "antigravity": re.compile(r"^(antigravity(\.exe)?|language_server[\w-]*(\.exe)?)$", re.I),
}
ARGS_RX = {  # Linux Electron builds often show comm=electron; match install dirs in argv
    "claude": re.compile(r"/(claude-desktop|Claude)/", re.I),
    "antigravity": re.compile(r"/antigravity[^/]*/", re.I),
}


def running(apps) -> dict[str, list[str]]:
    hits: dict[str, set] = collections.defaultdict(set)
    if IS_WIN:
        for line in run(["tasklist", "/fo", "csv", "/nh"]).splitlines():
            name = line.split('","')[0].strip('"')
            for app in apps:
                if PROC_RX[app].match(name):
                    hits[app].add(name)
    else:
        for line in run(["ps", "-eo", "pid=,comm=,args="]).splitlines():
            parts = line.split(None, 2)
            if len(parts) < 2 or parts[0] == str(os.getpid()):
                continue
            comm, args = parts[1], parts[2] if len(parts) > 2 else ""
            argv0 = os.path.basename(args.split()[0]) if args.strip() else ""
            for app in apps:
                if PROC_RX[app].match(comm) or PROC_RX[app].match(argv0) or ARGS_RX[app].search(args):
                    hits[app].add(comm if not argv0 else f"{comm} ({argv0})")
    return {a: sorted(v) for a, v in hits.items()}


def refuse_if_running(apps, allow_claude: bool = False) -> None:
    r = running(apps)
    if allow_claude and "claude" in r:
        print(f"WARNING: claude processes running {r.pop('claude')}; continuing because --allow-running. "
              "Only safe if Claude Desktop itself is closed (a Claude Code CLI alone is OK).")
    if r:
        sys.exit(f"REFUSING: close these apps first: {r}")


# ---------------------------------------------------------------- root discovery
def claude_desktop_candidates() -> list[Path]:
    c: list[Path] = []
    if IS_WIN:
        la, ad = env_path("LOCALAPPDATA"), env_path("APPDATA")
        if la:
            c += [Path(p) for p in glob.glob(str(la / "Claude-Data" / "claude_*"))]  # MSIX (verified)
            c += [Path(p) for p in glob.glob(str(la / "Packages" / "Claude_*" / "LocalCache" / "Roaming" / "Claude"))]
        if ad:
            c.append(ad / "Claude")  # classic installer
    else:
        xdg = env_path("XDG_CONFIG_HOME") or HOME / ".config"
        c += [xdg / "Claude", xdg / "claude", xdg / "claude-desktop", xdg / "Claude-Data"]
        c += [Path(p) for p in glob.glob(str(xdg / "Claude-Data" / "*"))]
        c += [Path(p) for p in glob.glob(str(HOME / ".local" / "share" / "Claude*"))]
        c += [Path(p) for p in glob.glob(str(HOME / ".var" / "app" / "*" / "config" / "Claude"))]  # flatpak
    return dedupe(c)


def is_claude_data_root(p: Path) -> bool:
    return p.is_dir() and any((p / m).exists() for m in ("claude-code-sessions", "claude_desktop_config.json", "config.json"))


def claude_data_root() -> Path | None:
    roots = [p for p in claude_desktop_candidates() if (p / "claude-code-sessions").is_dir()]
    return roots[0] if roots else None


def claude_code_root() -> Path:
    return env_path("CLAUDE_CONFIG_DIR") or HOME / ".claude"


def ag_data_roots() -> list[Path]:
    return [HOME / ".gemini" / "antigravity", HOME / ".gemini" / "antigravity-ide"]


def ag_electron_roots() -> list[Path]:
    if IS_WIN:
        ad = env_path("APPDATA")
        return [ad / "Antigravity"] if ad else []
    xdg = env_path("XDG_CONFIG_HOME") or HOME / ".config"
    return [xdg / "Antigravity", xdg / "antigravity"]


def app_versions() -> dict:
    v: dict = {}
    if IS_WIN:
        v["claude_desktop"] = run(["powershell", "-NoProfile", "-Command", "(Get-AppxPackage -Name Claude).Version"])
        la = env_path("LOCALAPPDATA")
        exe = next(iter(glob.glob(str(la / "Programs" / "[Aa]ntigravity" / "Antigravity.exe"))), None) if la else None
        if exe:
            v["antigravity"] = run(["powershell", "-NoProfile", "-Command", f"(Get-Item '{exe}').VersionInfo.ProductVersion"])
    else:
        pkgs = [l for l in run(["pacman", "-Q"]).splitlines() if re.search(r"claude|antigravity", l, re.I)]
        v["pacman"] = pkgs
        for pj in glob.glob("/opt/*ntigravity*/resources/app/package.json") + glob.glob("/usr/*/antigravity*/resources/app/package.json"):
            try:
                v.setdefault("antigravity_package_json", {})[pj] = json.loads(Path(pj).read_text()).get("version")
            except (OSError, ValueError):
                pass
    if shutil.which("claude"):
        v["claude_code_cli"] = run(["claude", "--version"])
    return v


# ---------------------------------------------------------------- SQLite snapshots
def snapshot_db(src: Path, dst, app_running: bool) -> sqlite3.Connection:
    """Consistent single-file copy of a (possibly WAL) database, without touching the original.

    App closed: copy db/-wal/-shm to a temp dir, let SQLite recover there, back up from the copy.
    App running: SQLite online backup API from a read-only connection on the live file.
    Returns the open destination connection (dst may be ':memory:' or a path).
    """
    tmp = None
    if app_running:
        s = sqlite3.connect(src.resolve().as_uri() + "?mode=ro", uri=True)
    else:
        tmp = Path(tempfile.mkdtemp(prefix="cv0-"))
        for suf in ("", "-wal", "-shm"):
            f = Path(str(src) + suf)
            if f.exists():
                shutil.copy2(f, tmp / (src.name + suf))
        s = sqlite3.connect(str(tmp / src.name))
    d = sqlite3.connect(dst if isinstance(dst, str) else str(dst))
    s.backup(d)
    s.close()
    if tmp:
        shutil.rmtree(tmp, ignore_errors=True)
    return d


def schema_fp(con: sqlite3.Connection) -> str:
    sqls = sorted(r[0] for r in con.execute("select sql from sqlite_master where sql is not null"))
    uv = con.execute("pragma user_version").fetchone()[0]
    return f"uv{uv}:" + hashlib.sha256("\n".join(sqls).encode()).hexdigest()[:16]


def rows_as_dicts(con: sqlite3.Connection, sql: str, params=()) -> list[dict]:
    cur = con.execute(sql, params)
    cols = [d[0] for d in cur.description]
    return [dict(zip(cols, r)) for r in cur.fetchall()]


def table_columns(con: sqlite3.Connection, table: str) -> list[str]:
    return [r[1] for r in con.execute(f'pragma table_info("{table}")')]


# ---------------------------------------------------------------- path mapping (pure; unit-tested)
def load_map(path: Path) -> list[tuple[str, str]]:
    data = json.loads(Path(path).read_text(encoding="utf-8"))
    return [(m["windows"].rstrip("\\/"), m["linux"].rstrip("/")) for m in data["mappings"]]


def map_path(s: str, target: str, pairs) -> str | None:
    """Convert an absolute path to `target` OS. Native paths pass through; foreign unmapped -> None."""
    pairs = [(w.rstrip("\\/"), l.rstrip("/")) for w, l in pairs]
    if target == "linux":
        if not WIN_ABS.match(s):
            return s
        norm = s.replace("/", "\\")
        for w, l in sorted(pairs, key=lambda x: -len(x[0])):
            wn = w.replace("/", "\\")
            if norm.lower() == wn.lower() or norm.lower().startswith(wn.lower() + "\\"):
                return l + norm[len(wn):].replace("\\", "/")
        return None
    if not s.startswith("/"):
        return s
    for w, l in sorted(pairs, key=lambda x: -len(x[1])):
        if s == l or s.startswith(l + "/"):
            return w.replace("/", "\\") + s[len(l):].replace("/", "\\")
    return None


def uri_to_path(uri: str) -> str | None:
    if not uri.startswith("file://"):
        return None
    p = unquote(uri[len("file://"):])
    if re.match(r"^/[A-Za-z]:", p):
        return p[1:].replace("/", "\\")
    return p


def path_to_uri(p: str, target: str) -> str:
    if target == "windows":  # VS Code canonical form: lowercase drive, encoded colon
        return "file:///" + p[0].lower() + "%3A" + quote(p[2:].replace("\\", "/"), safe="/")
    return "file://" + quote(p, safe="/")


def map_uri(uri: str, target: str, pairs) -> str | None:
    p = uri_to_path(uri)
    if p is None:
        return uri
    m = map_path(p, target, pairs)
    return None if m is None else path_to_uri(m, target)


def encode_project_dir(cwd: str) -> str:
    """Claude Code's ~/.claude/projects folder name: every non-alphanumeric char -> '-'.
    Verified: 'C:\\' -> 'C--', '/home/david/Documents/office-works/seo' -> '-home-david-Documents-office-works-seo'.
    Unverified: truncation/hash for very long paths."""
    return re.sub(r"[^A-Za-z0-9]", "-", cwd)


def looks_like_abs_path(s: str) -> bool:
    return bool(WIN_ABS.match(s)) or (s.startswith("/") and s.count("/") >= 2 and " " not in s[:3])


def rewrite_tree(obj, target: str, pairs, stats: dict):
    """Recursively rewrite whole-string absolute paths and file:// URIs. Unmapped ones are kept + reported."""
    if isinstance(obj, dict):
        return {k: rewrite_tree(v, target, pairs, stats) for k, v in obj.items()}
    if isinstance(obj, list):
        return [rewrite_tree(v, target, pairs, stats) for v in obj]
    if isinstance(obj, str):
        if obj.startswith("file://"):
            m = map_uri(obj, target, pairs)
        elif looks_like_abs_path(obj):
            m = map_path(obj, target, pairs)
        else:
            return obj
        if m is None:
            stats.setdefault("unmapped", []).append(obj)
            return obj
        if m != obj:
            stats["rewritten"] = stats.get("rewritten", 0) + 1
        return m
    return obj


def rewrite_transcript_line(line: str, target: str, pairs, stats: dict) -> str:
    """Rewrite only top-level metadata path keys; message bodies stay byte-identical."""
    if not line.strip():
        return line
    try:
        obj = json.loads(line)
    except ValueError:
        stats["bad_lines"] = stats.get("bad_lines", 0) + 1
        return line
    if not isinstance(obj, dict) or not any(k in obj for k in TRANSCRIPT_PATH_KEYS):
        return line
    for k in TRANSCRIPT_PATH_KEYS:
        if isinstance(obj.get(k), str):
            obj[k] = rewrite_tree(obj[k], target, pairs, stats)
    return json.dumps(obj, ensure_ascii=False, separators=(",", ":"))


def uri_style(uri: str) -> str:
    m = re.match(r"^(file:///(?:[A-Za-z](?::|%3A)|[^/]+))", uri)
    return m.group(1) if m else uri.split(":", 1)[0] + ":"


# ---------------------------------------------------------------- discover
def discover_claude_desktop(root: Path) -> dict:
    info: dict = {"root": str(root), "exists": root.exists(), "is_data_root": is_claude_data_root(root)}
    if not info["is_data_root"]:
        return info
    info["sensitive_present_never_exported"] = sorted(n for n in SENSITIVE if (root / n).exists() or (root / "Network" / n).exists())
    for sub in ("claude-code-sessions", "local-agent-mode-sessions", "IndexedDB", "Local Storage", "vm_bundles"):
        if (root / sub).exists():
            info.setdefault("subdirs", {})[sub] = dir_stats(root / sub)
    sess = list((root / "claude-code-sessions").rglob("local_*.json"))
    styles, orgs = collections.Counter(), collections.Counter()
    for f in sess:
        orgs[str(f.parent.relative_to(root / "claude-code-sessions"))] += 1
        try:
            cwd = json.loads(f.read_text(encoding="utf-8")).get("cwd", "")
        except (OSError, ValueError):
            styles["unreadable"] += 1
            continue
        styles["windows" if WIN_ABS.match(cwd) else "posix" if cwd.startswith("/") else "other"] += 1
    info["code_sessions"] = {"count": len(sess), "org_dirs": dict(orgs), "cwd_styles": dict(styles)}
    info["cowork_session_dirs"] = len([p for p in (root / "local-agent-mode-sessions").glob("*/*") if p.is_dir()]) if (root / "local-agent-mode-sessions").exists() else 0
    return info


def discover_claude_code(root: Path) -> dict:
    info: dict = {"root": str(root), "exists": root.exists()}
    proj = root / "projects"
    if proj.exists():
        styles = collections.Counter("windows" if re.match(r"^[A-Za-z]--", d.name) else "posix" if d.name.startswith("-") else "other"
                                     for d in proj.iterdir() if d.is_dir())
        info["project_dirs"] = dict(styles)
        info["transcripts"] = len(list(proj.glob("*/*.jsonl")))
        info["projects_size"] = dir_stats(proj)
    info["credentials_file_present_never_exported"] = (root / ".credentials.json").exists()
    return info


def discover_antigravity(root: Path, app_running: bool) -> dict:
    info: dict = {"root": str(root), "exists": root.exists()}
    if not root.exists():
        return info
    conv = root / "conversations"
    if conv.exists():
        exts = collections.Counter(p.suffix if p.suffix in (".db", ".pb") else "other" for p in conv.iterdir() if p.is_file())
        info["conversations"] = dict(exts)
        fps = collections.Counter()
        for db in conv.glob("*.db"):
            try:
                con = snapshot_db(db, ":memory:", app_running)
                fps[schema_fp(con)] += 1
                con.close()
            except sqlite3.Error as e:
                fps[f"error:{e}"] += 1
        info["conversation_db_schema_fps"] = dict(fps)
        ents = [entropy(p.read_bytes()[: 1 << 20]) for p in conv.glob("*.pb")]
        if ents:
            info["pb_entropy"] = {"min": round(min(ents), 3), "max": round(max(ents), 3), "note": "~8.0 = encrypted/compressed"}
    if (root / "brain").exists():
        info["brain_dirs"] = sum(1 for p in (root / "brain").iterdir() if p.is_dir())
    sdb = root / "conversation_summaries.db"
    if sdb.exists():
        con = snapshot_db(sdb, ":memory:", app_running)
        rows = rows_as_dicts(con, "select workspace_uris, app_data_dir from conversation_summaries")
        styles, appdirs = collections.Counter(), collections.Counter(r["app_data_dir"] for r in rows)
        for r in rows:
            try:
                for u in json.loads(r["workspace_uris"] or "[]"):
                    styles[uri_style(u)] += 1
            except ValueError:
                styles["unparseable"] += 1
        info["summary_db"] = {
            "schema_fp": schema_fp(con), "rows": len(rows), "fts_rows": con.execute("select count(*) from conversations_fts").fetchone()[0],
            "workspace_uri_styles": dict(styles), "app_data_dir": dict(appdirs),
        }
        con.close()
    return info


def cmd_discover(args) -> None:
    run_state = running(["claude", "antigravity"])
    ag_running = "antigravity" in run_state
    report = {
        "os": OS, "platform": platform.platform(), "host": platform.node(), "generated_utc": now_tag(),
        "python": sys.version.split()[0], "running": run_state, "versions": app_versions(),
        "claude_desktop": [discover_claude_desktop(p) for p in claude_desktop_candidates()],
        "claude_code": discover_claude_code(claude_code_root()),
        "antigravity": [discover_antigravity(p, ag_running) for p in ag_data_roots()],
        "antigravity_other_dirs": sorted(str(p) for p in (HOME / ".gemini").glob("antigravity*") if p not in ag_data_roots()),
        "antigravity_electron": [{"root": str(p), "exists": p.exists()} for p in ag_electron_roots()],
    }
    out = OUT / f"discover-{OS}-{report['generated_utc']}.json"
    write_json(out, report)
    print(json.dumps(report, indent=2, default=str))
    print(f"\nwrote {out}")


# ---------------------------------------------------------------- export-probe
def pick_claude_session(root: Path, cc_root: Path, want: str | None):
    best = None
    cutoff_ms = (time.time() - 86400) * 1000
    for f in (root / "claude-code-sessions").rglob("local_*.json"):
        try:
            j = json.loads(f.read_text(encoding="utf-8"))
        except (OSError, ValueError):
            continue
        if want and j.get("sessionId") != want:
            continue
        cwd, cli = j.get("cwd", ""), j.get("cliSessionId")
        native = WIN_ABS.match(cwd) if IS_WIN else cwd.startswith("/")
        if not want and (not native or not cli or j.get("lastActivityAt", 0) > cutoff_ms):
            continue  # skip remote/foreign-cwd sessions and anything active in the last 24h
        tx = next(iter((cc_root / "projects").glob(f"*/{cli}.jsonl")), None) if cli else None
        if not tx:
            continue
        if want or best is None or tx.stat().st_size < best[2].stat().st_size:
            best = (f, j, tx)
    return best


def cmd_export_probe(args) -> None:
    run_state = running(["claude", "antigravity"])
    tag = now_tag()
    bundle = OUT / f"bundle-{OS}-{tag}"
    manifest: dict = {"source_os": OS, "host": platform.node(), "created_utc": tag, "versions": app_versions(),
                      "files": {}, "antigravity": [], "claude": None}

    def add(rel: str, src_copy) -> None:
        dst = bundle / rel
        dst.parent.mkdir(parents=True, exist_ok=True)
        src_copy(dst)
        manifest["files"][rel] = sha256(dst)

    # --- Antigravity
    ag = Path(args.ag_root)
    ag_running = "antigravity" in run_state
    sdb = ag / "conversation_summaries.db"
    if sdb.exists():
        scon = snapshot_db(sdb, ":memory:", ag_running)
        manifest["antigravity_summary_schema_fp"] = schema_fp(scon)
        rows = {r["conversation_id"]: r for r in rows_as_dicts(scon, "select * from conversation_summaries")}
        conv = ag / "conversations"
        ids = list(args.ag_id or [])
        if not ids:
            # prefer conversations that are search-indexed on the source, so the re-index test is meaningful
            indexed = {r[0] for r in scon.execute("select distinct conversation_id from conversations_fts")}
            for ext in (".db", ".pb"):
                cands = [p for p in conv.glob(f"*{ext}") if p.stem in rows and (ag / "brain" / p.stem).is_dir()]
                cands = [p for p in cands if p.stem in indexed] or cands
                if cands:
                    ids.append(min(cands, key=lambda p: p.stat().st_size).stem)
        for cid in ids:
            src = next((conv / f"{cid}{e}" for e in (".db", ".pb") if (conv / f"{cid}{e}").exists()), None)
            if not src or cid not in rows:
                print(f"skip {cid}: no conversation file or summary row")
                continue
            rel = f"antigravity/conversations/{src.name}"
            if src.suffix == ".db":
                add(rel, lambda d, s=src: snapshot_db(s, d, ag_running).close())
            else:
                add(rel, lambda d, s=src: shutil.copy2(s, d))
            brain = ag / "brain" / cid
            for f in (p for p in brain.rglob("*") if p.is_file()):
                add(f"antigravity/brain/{cid}/{f.relative_to(brain).as_posix()}", lambda d, s=f: shutil.copy2(s, d))
            fts = rows_as_dicts(scon, "select * from conversations_fts where conversation_id = ?", (cid,))
            manifest["antigravity"].append({"id": cid, "format": src.suffix[1:], "title": rows[cid]["title"] or rows[cid]["preview"][:60],
                                            "summary_row": b64ify(rows[cid]), "fts_rows": [b64ify(r) for r in fts]})
        scon.close()

    # --- Claude Code-tab session
    croot, cc = claude_data_root(), claude_code_root()
    picked = pick_claude_session(croot, cc, args.claude_session) if croot else None
    if picked:
        f, j, tx = picked
        add(f"claude/session/{f.name}", lambda d: shutil.copy2(f, d))
        add(f"claude/transcript/{tx.name}", lambda d: shutil.copy2(tx, d))
        side = tx.with_suffix("")
        if side.is_dir():
            for s in (p for p in side.rglob("*") if p.is_file()):
                add(f"claude/transcript/{side.name}/{s.relative_to(side).as_posix()}", lambda d, s=s: shutil.copy2(s, d))
        manifest["claude"] = {"sessionId": j["sessionId"], "cliSessionId": j["cliSessionId"], "title": j.get("title"),
                              "source_cwd": j.get("cwd"), "source_org_rel": f.parent.relative_to(croot / "claude-code-sessions").as_posix(),
                              "source_project_dir": tx.parent.name}
    else:
        print("no eligible Claude Code-tab session (needs native cwd, transcript, idle > 24h); use --claude-session")

    write_json(bundle / "manifest.json", manifest)
    summary = {"antigravity": [{"id": a["id"], "format": a["format"], "fts_rows": len(a["fts_rows"])} for a in manifest["antigravity"]],
               "claude": {k: manifest["claude"][k] for k in ("sessionId", "cliSessionId", "source_project_dir")} if manifest["claude"] else None,
               "file_count": len(manifest["files"])}
    print(json.dumps(summary, indent=2))
    print(f"\nbundle: {bundle}  ({dir_stats(bundle)['mb']} MB). Contains private conversation data; keep it local.")


# ---------------------------------------------------------------- journal
class Journal:
    def __init__(self, path: Path, data: dict | None = None):
        self.path, self.data = path, data or {"os": OS, "created_utc": now_tag(), "ops": [], "imported_sha": {}}

    def op(self, **kw) -> None:  # write-ahead: recorded before the change happens
        self.data["ops"].append(kw)
        self.save()

    def save(self) -> None:
        write_json(self.path, self.data)


def verify_bundle(bundle: Path) -> dict:
    m = json.loads((bundle / "manifest.json").read_text(encoding="utf-8"))
    bad = [rel for rel, h in m["files"].items() if not (bundle / rel).exists() or sha256(bundle / rel) != h]
    if bad:
        sys.exit(f"checksum mismatch / missing: {bad[:10]}")
    return m


def apps_in_bundle(m: dict, apps: list[str]) -> list[str]:
    return [a for a in apps if (a == "antigravity" and m["antigravity"]) or (a == "claude" and m["claude"])]


# ---------------------------------------------------------------- import-probe
def cmd_import_probe(args) -> None:
    bundle = Path(args.bundle)
    m = verify_bundle(bundle)
    pairs = load_map(Path(args.map))
    apps = apps_in_bundle(m, args.apps.split(","))
    if m["source_os"] == OS:
        print("NOTE: same-OS import (control run).")
    refuse_if_running(apps, allow_claude=args.allow_running)
    plan, warnings = [], []
    ag = Path(args.ag_root)
    sdb = ag / "conversation_summaries.db"

    # ---- plan Antigravity
    ag_items = []
    if "antigravity" in apps:
        tcon = snapshot_db(sdb, ":memory:", False) if sdb.exists() else None  # planning never touches the live DB
        if not tcon:
            sys.exit(f"no {sdb}: open Antigravity once on this OS first")
        tgt_fp = schema_fp(tcon)
        if tgt_fp != m.get("antigravity_summary_schema_fp"):
            warnings.append(f"summary DB schema differs: source {m.get('antigravity_summary_schema_fp')} vs target {tgt_fp}")
        tcols = set(table_columns(tcon, "conversation_summaries"))
        for it in m["antigravity"]:
            cid = it["id"]
            dst = ag / "conversations" / f"{cid}.{it['format']}"
            if dst.exists() or (ag / "brain" / cid).exists() or tcon.execute(
                    "select 1 from conversation_summaries where conversation_id=?", (cid,)).fetchone():
                warnings.append(f"conflict: {cid} already exists on target, skipped")
                continue
            row = unb64(it["summary_row"])
            stats: dict = {}
            uris = [rewrite_tree(u, OS, pairs, stats) for u in json.loads(row.get("workspace_uris") or "[]")]
            row["workspace_uris"] = json.dumps(uris)
            if stats.get("unmapped"):
                warnings.append(f"{cid}: unmapped workspace URIs kept as-is: {stats['unmapped']}")
            row = {k: v for k, v in row.items() if k in tcols}
            ag_items.append((it, dst, row))
            plan.append(f"AG  copy {it['format']} conversation {cid} ('{it['title']}') + brain dir; "
                        f"summary row: {args.summary}; fts rows ({len(it['fts_rows'])}): {args.fts}; workspace_uris -> {uris}")
        tcon.close()

    # ---- plan Claude
    claude_plan = None
    if "claude" in apps:
        c = m["claude"]
        croot, cc = claude_data_root(), claude_code_root()
        if not croot:
            sys.exit("no Claude Desktop data root with claude-code-sessions on this OS; open the Code tab once first")
        sessions = croot / "claude-code-sessions"
        if args.claude_org_dir:
            org = Path(args.claude_org_dir)
        elif (sessions / c["source_org_rel"]).is_dir():
            org = sessions / c["source_org_rel"]
        else:
            orgs = sorted({p.parent for p in sessions.rglob("local_*.json")})
            if len(orgs) != 1:
                sys.exit(f"cannot choose target org dir; pass --claude-org-dir one of: {[str(o) for o in orgs]}")
            org = orgs[0]
        sess_src = next((bundle / "claude" / "session").glob("local_*.json"))
        stats: dict = {}
        sj = rewrite_tree(json.loads(sess_src.read_text(encoding="utf-8")), OS, pairs, stats)
        new_cwd = sj.get("cwd", "")
        if stats.get("unmapped"):
            warnings.append(f"Claude session: unmapped paths kept as-is: {sorted(set(stats['unmapped']))[:8]}")
        if not Path(new_cwd).is_dir():
            warnings.append(f"Claude session cwd does not exist on this OS: {new_cwd}")
        dst_json = org / sess_src.name
        proj = cc / "projects" / encode_project_dir(new_cwd)
        dst_tx = proj / f"{c['cliSessionId']}.jsonl"
        if dst_json.exists() or dst_tx.exists():
            warnings.append("conflict: Claude session or transcript already exists on target, skipped")
        else:
            claude_plan = (sj, dst_json, proj, dst_tx)
            plan.append(f"CC  write {dst_json} (cwd {c['source_cwd']} -> {new_cwd}, {stats.get('rewritten', 0)} paths rewritten)")
            plan.append(f"CC  write {dst_tx} (+ sidecar dir if any; top-level {'/'.join(TRANSCRIPT_PATH_KEYS)} rewritten)")

    print("PLAN:\n  " + "\n  ".join(plan or ["(nothing)"]))
    for w in warnings:
        print("WARN:", w)
    if not args.yes:
        print("\ndry run; re-run with --yes to apply")
        return

    j = Journal(OUT / f"journal-{OS}-{now_tag()}.json")
    j.data.update(kind="import-probe", bundle=str(bundle), apps=apps,
                  allowed_roots=[str(ag), str(claude_code_root())] + ([str(claude_data_root())] if claude_data_root() else []))
    j.save()

    # ---- apply Antigravity
    if ag_items:
        backup = OUT / f"backup-conversation_summaries-{OS}-{now_tag()}.db"
        snapshot_db(sdb, backup, False).close()
        j.data["summary_backup"] = str(backup)
        j.save()
        for it, dst, row in ag_items:
            cid = it["id"]
            j.op(op="create_file", path=str(dst))
            shutil.copy2(bundle / "antigravity" / "conversations" / dst.name, dst)
            j.data["imported_sha"][str(dst)] = sha256(dst)
            bdst = ag / "brain" / cid
            j.op(op="create_dir", path=str(bdst))
            shutil.copytree(bundle / "antigravity" / "brain" / cid, bdst)
            con = sqlite3.connect(str(sdb))
            try:
                if args.summary == "insert":
                    j.op(op="insert_summary", db=str(sdb), id=cid)
                    con.execute(f"insert into conversation_summaries ({','.join(row)}) values ({','.join('?' * len(row))})", list(row.values()))
                if args.fts == "insert":
                    j.op(op="insert_fts", db=str(sdb), id=cid)
                    fcols = set(table_columns(con, "conversations_fts"))
                    for fr in map(unb64, it["fts_rows"]):
                        fr = {k: v for k, v in fr.items() if k in fcols}
                        con.execute(f"insert into conversations_fts ({','.join(fr)}) values ({','.join('?' * len(fr))})", list(fr.values()))
                con.commit()
            finally:
                con.close()
            print(f"imported AG {cid}")

    # ---- apply Claude
    if claude_plan:
        sj, dst_json, proj, dst_tx = claude_plan
        if not proj.exists():
            j.op(op="create_dir", path=str(proj))
            proj.mkdir(parents=True)
        j.op(op="create_file", path=str(dst_json))
        write_json(dst_json, sj)
        j.data["imported_sha"][str(dst_json)] = sha256(dst_json)
        stats: dict = {}
        j.op(op="create_file", path=str(dst_tx))
        src_tx = bundle / "claude" / "transcript" / dst_tx.name
        lines = src_tx.read_text(encoding="utf-8").splitlines()
        dst_tx.write_text("\n".join(rewrite_transcript_line(l, OS, pairs, stats) for l in lines) + "\n", encoding="utf-8", newline="\n")
        j.data["imported_sha"][str(dst_tx)] = sha256(dst_tx)
        side_src = src_tx.with_suffix("")
        if side_src.is_dir():
            side_dst = proj / side_src.name
            j.op(op="create_dir", path=str(side_dst))
            for s in (p for p in side_src.rglob("*") if p.is_file()):
                d = side_dst / s.relative_to(side_src)
                d.parent.mkdir(parents=True, exist_ok=True)
                if s.suffix == ".jsonl":
                    d.write_text("\n".join(rewrite_transcript_line(l, OS, pairs, stats) for l in s.read_text(encoding="utf-8").splitlines()) + "\n",
                                 encoding="utf-8", newline="\n")
                else:
                    shutil.copy2(s, d)
        print(f"imported Claude session {sj['sessionId']} ({stats.get('rewritten', 0)} transcript paths rewritten, unmapped: {len(stats.get('unmapped', []))})")
    j.save()
    print(f"\njournal: {j.path}\nNext: open the app(s), look for the probe titles, then run: check --journal {j.path}")


# ---------------------------------------------------------------- fts-drop (same-OS re-index test)
def cmd_fts_drop(args) -> None:
    ag = Path(args.ag_root)
    sdb = ag / "conversation_summaries.db"
    refuse_if_running(["antigravity"])
    con = sqlite3.connect(str(sdb))
    title = con.execute("select coalesce(nullif(title,''), substr(preview,1,60)) from conversation_summaries where conversation_id=?", (args.id,)).fetchone()
    n = con.execute("select count(*) from conversations_fts where conversation_id=?", (args.id,)).fetchone()[0]
    con.close()
    if not title:
        sys.exit(f"{args.id} not in conversation_summaries")
    print(f"PLAN: delete {n} search-index rows for {args.id} ('{title[0]}'); summary row and conversation file untouched")
    if not args.yes:
        print("dry run; re-run with --yes")
        return
    j = Journal(OUT / f"journal-{OS}-{now_tag()}.json")
    backup = OUT / f"backup-conversation_summaries-{OS}-{now_tag()}.db"
    snapshot_db(sdb, backup, False).close()
    j.data.update(kind="fts-drop", apps=["antigravity"], summary_backup=str(backup), allowed_roots=[str(ag)], fts_rows_before=n)
    j.op(op="drop_fts", db=str(sdb), id=args.id, backup=str(backup))
    con = sqlite3.connect(str(sdb))
    con.execute("delete from conversations_fts where conversation_id=?", (args.id,))
    con.commit()
    con.close()
    print(f"dropped. Now open Antigravity, wait ~1 min, search for a word from that conversation, close it, then run:\n"
          f"  check --journal {j.path}")


# ---------------------------------------------------------------- check
def cmd_check(args) -> None:
    jd = json.loads(Path(args.journal).read_text(encoding="utf-8"))
    run_state = running(["claude", "antigravity"])
    res: dict = {"os": OS, "checked_utc": now_tag(), "journal": args.journal, "kind": jd.get("kind"), "running": run_state, "items": []}
    for op in jd["ops"]:
        p = Path(op.get("path", op.get("db", "")))
        item: dict = {"op": op["op"], "path": str(p), "exists": p.exists()}
        if op["op"] == "create_file" and p.exists():
            item["modified_by_app"] = sha256(p) != jd["imported_sha"].get(str(p))
            item["size"] = p.stat().st_size
            if p.name.startswith("local_") and p.suffix == ".json":
                s = json.loads(p.read_text(encoding="utf-8"))
                item.update({k: s.get(k) for k in ("title", "cwd", "isArchived", "lastActivityAt", "completedTurns")})
        if op["op"] in ("insert_summary", "insert_fts", "drop_fts") and p.exists():
            con = snapshot_db(p, ":memory:", "antigravity" in run_state)
            r = rows_as_dicts(con, "select title, preview, step_count, last_modified_time, workspace_uris from conversation_summaries where conversation_id=?", (op["id"],))
            item["summary_row"] = r[0] if r else None
            item["fts_rows_now"] = con.execute("select count(*) from conversations_fts where conversation_id=?", (op["id"],)).fetchone()[0]
            if op["op"] == "drop_fts":
                item["fts_rows_before_drop"] = jd.get("fts_rows_before")
                item["reindexed"] = item["fts_rows_now"] > 0
            con.close()
        res["items"].append(item)
    out = OUT / f"check-{OS}-{res['checked_utc']}.json"
    write_json(out, res)
    print(json.dumps(res, indent=2, default=str))
    print(f"\nwrote {out}")


# ---------------------------------------------------------------- rollback
def within(p: Path, roots) -> bool:
    rp = p.resolve()
    return any(rp == Path(r).resolve() or Path(r).resolve() in rp.parents for r in roots)


def cmd_rollback(args) -> None:
    jd = json.loads(Path(args.journal).read_text(encoding="utf-8"))
    refuse_if_running(jd.get("apps", []), allow_claude=args.allow_running)
    ops = list(reversed(jd["ops"]))
    print("PLAN (reverse order):")
    for op in ops:
        print(f"  undo {op['op']}: {op.get('path') or op.get('id')}")
    if not args.yes:
        print("dry run; re-run with --yes")
        return
    for op in ops:
        kind = op["op"]
        if kind in ("create_file", "create_dir"):
            p = Path(op["path"])
            if not p.exists():
                continue
            if not within(p, jd["allowed_roots"]):
                print(f"SKIP (outside allowed roots): {p}")
                continue
            shutil.rmtree(p) if kind == "create_dir" else p.unlink()
        elif kind in ("insert_summary", "insert_fts"):
            con = sqlite3.connect(op["db"])
            table = "conversation_summaries" if kind == "insert_summary" else "conversations_fts"
            con.execute(f"delete from {table} where conversation_id=?", (op["id"],))
            con.commit()
            con.close()
        elif kind == "drop_fts":
            con = sqlite3.connect(op["db"])
            if con.execute("select count(*) from conversations_fts where conversation_id=?", (op["id"],)).fetchone()[0] == 0:
                b = sqlite3.connect(op["backup"])
                cols = [c for c in table_columns(b, "conversations_fts")]
                for r in b.execute(f"select {','.join(cols)} from conversations_fts where conversation_id=?", (op["id"],)):
                    con.execute(f"insert into conversations_fts ({','.join(cols)}) values ({','.join('?' * len(cols))})", r)
                b.close()
                con.commit()
            con.close()
        print(f"undone {kind}: {op.get('path') or op.get('id')}")
    print(f"rollback complete. Full pre-change DB copy kept at: {jd.get('summary_backup')}")


# ---------------------------------------------------------------- CLI
def main(argv=None) -> None:
    ap = argparse.ArgumentParser(prog="cv0", description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = ap.add_subparsers(dest="cmd", required=True)
    default_ag = str(HOME / ".gemini" / "antigravity")

    sub.add_parser("discover").set_defaults(fn=cmd_discover)

    p = sub.add_parser("export-probe")
    p.add_argument("--ag-root", default=default_ag)
    p.add_argument("--ag-id", action="append", help="conversation UUID (repeatable); default: smallest .db and .pb")
    p.add_argument("--claude-session", help="local_<uuid> sessionId; default: smallest idle native session")
    p.set_defaults(fn=cmd_export_probe)

    p = sub.add_parser("import-probe")
    p.add_argument("--bundle", required=True)
    p.add_argument("--map", required=True, help="pathmap.json")
    p.add_argument("--apps", default="antigravity,claude")
    p.add_argument("--ag-root", default=default_ag)
    p.add_argument("--summary", choices=["insert", "skip"], default="insert", help="insert the conversation_summaries row")
    p.add_argument("--fts", choices=["insert", "skip"], default="skip", help="insert search-index rows (skip tests re-indexing)")
    p.add_argument("--claude-org-dir")
    p.add_argument("--allow-running", action="store_true", help="ignore running 'claude' (CLI only; never Desktop)")
    p.add_argument("--yes", action="store_true")
    p.set_defaults(fn=cmd_import_probe)

    p = sub.add_parser("fts-drop")
    p.add_argument("--id", required=True)
    p.add_argument("--ag-root", default=default_ag)
    p.add_argument("--yes", action="store_true")
    p.set_defaults(fn=cmd_fts_drop)

    p = sub.add_parser("check")
    p.add_argument("--journal", required=True)
    p.set_defaults(fn=cmd_check)

    p = sub.add_parser("rollback")
    p.add_argument("--journal", required=True)
    p.add_argument("--allow-running", action="store_true")
    p.add_argument("--yes", action="store_true")
    p.set_defaults(fn=cmd_rollback)

    args = ap.parse_args(argv)
    args.fn(args)


if __name__ == "__main__":
    main()
