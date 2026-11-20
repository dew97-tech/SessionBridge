"""Unit tests for cv0's pure path-mapping logic. Run: python -m unittest test_cv0 -v"""
import json
import sqlite3
import tempfile
import unittest
from pathlib import Path

import cv0

PAIRS = [("G:\\Office Work Kandari", "/home/david/Documents/office-works"), ("C:\\Users\\DEW", "/home/david")]


class MapPath(unittest.TestCase):
    def test_win_to_linux_longest_prefix(self):
        self.assertEqual(cv0.map_path("G:\\Office Work Kandari\\seo\\api", "linux", PAIRS), "/home/david/Documents/office-works/seo/api")
        self.assertEqual(cv0.map_path("C:\\Users\\DEW\\projects\\x", "linux", PAIRS), "/home/david/projects/x")

    def test_win_case_and_slash_insensitive(self):
        self.assertEqual(cv0.map_path("g:/office work kandari/CV", "linux", PAIRS), "/home/david/Documents/office-works/CV")

    def test_prefix_must_end_at_separator(self):
        self.assertIsNone(cv0.map_path("C:\\Users\\DEWX\\a", "linux", PAIRS))

    def test_exact_root(self):
        self.assertEqual(cv0.map_path("C:\\Users\\DEW", "linux", PAIRS), "/home/david")

    def test_linux_to_win(self):
        self.assertEqual(cv0.map_path("/home/david/Documents/office-works/seo", "windows", PAIRS), "G:\\Office Work Kandari\\seo")
        self.assertEqual(cv0.map_path("/home/david/.claude", "windows", PAIRS), "C:\\Users\\DEW\\.claude")

    def test_native_passthrough_and_unmapped(self):
        self.assertEqual(cv0.map_path("/opt/x", "linux", PAIRS), "/opt/x")
        self.assertEqual(cv0.map_path("D:\\x", "windows", PAIRS), "D:\\x")
        self.assertIsNone(cv0.map_path("D:\\x", "linux", PAIRS))
        self.assertIsNone(cv0.map_path("/srv/x", "windows", PAIRS))

    def test_drive_root_mapping(self):
        self.assertEqual(cv0.map_path("C:\\foo", "linux", [("C:\\", "/mnt/c")]), "/mnt/c/foo")


class MapUri(unittest.TestCase):
    def test_both_windows_uri_encodings(self):
        for u in ("file:///g:/Office%20Work%20Kandari/JB%20Site", "file:///g%3A/Office%20Work%20Kandari/JB%20Site"):
            self.assertEqual(cv0.map_uri(u, "linux", PAIRS), "file:///home/david/Documents/office-works/JB%20Site")

    def test_linux_to_windows_canonical(self):
        self.assertEqual(cv0.map_uri("file:///home/david/Documents/office-works/JB%20Site", "windows", PAIRS),
                         "file:///g%3A/Office%20Work%20Kandari/JB%20Site")

    def test_roundtrip(self):
        u = "file:///g%3A/Office%20Work%20Kandari/a%20b/c"
        self.assertEqual(cv0.map_uri(cv0.map_uri(u, "linux", PAIRS), "windows", PAIRS), u)

    def test_non_file_uri_untouched(self):
        self.assertEqual(cv0.map_uri("vscode-remote://ssh/x", "linux", PAIRS), "vscode-remote://ssh/x")


class ProjectDir(unittest.TestCase):
    def test_matches_observed_names(self):
        self.assertEqual(cv0.encode_project_dir("C:\\"), "C--")
        self.assertEqual(cv0.encode_project_dir("/home/david/Documents/office-works/seo"), "-home-david-Documents-office-works-seo")
        self.assertEqual(cv0.encode_project_dir("G:\\Office Work Kandari\\seo"), "G--Office-Work-Kandari-seo")


class Rewrite(unittest.TestCase):
    def test_tree_rewrites_paths_reports_unmapped_ignores_text(self):
        stats = {}
        out = cv0.rewrite_tree({"cwd": "G:\\Office Work Kandari\\x", "n": ["D:\\other\\y", "hello", "/compact"], "k": 3}, "linux", PAIRS, stats)
        self.assertEqual(out["cwd"], "/home/david/Documents/office-works/x")
        self.assertEqual(out["n"], ["D:\\other\\y", "hello", "/compact"])
        self.assertEqual(stats["unmapped"], ["D:\\other\\y"])
        self.assertEqual(stats["rewritten"], 1)

    def test_transcript_line_only_top_level_keys(self):
        line = json.dumps({"type": "user", "cwd": "C:\\Users\\DEW\\p", "message": {"content": "see C:\\Users\\DEW\\p\\f.py"}})
        out = json.loads(cv0.rewrite_transcript_line(line, "linux", PAIRS, {}))
        self.assertEqual(out["cwd"], "/home/david/p")
        self.assertEqual(out["message"]["content"], "see C:\\Users\\DEW\\p\\f.py")

    def test_transcript_line_without_path_keys_is_byte_identical(self):
        line = '{"type":"summary",  "x": 1}'
        self.assertEqual(cv0.rewrite_transcript_line(line, "linux", PAIRS, {}), line)


class Snapshot(unittest.TestCase):
    def test_wal_db_snapshot_includes_uncheckpointed_frames(self):
        with tempfile.TemporaryDirectory() as d:
            src = Path(d) / "a.db"
            con = sqlite3.connect(src)
            con.execute("pragma journal_mode=wal")
            con.execute("pragma wal_autocheckpoint=0")
            con.execute("create table t(x)")
            con.executemany("insert into t values (?)", [(i,) for i in range(100)])
            con.commit()  # frames live only in a.db-wal while `con` stays open
            self.assertTrue(Path(str(src) + "-wal").stat().st_size > 0)
            for running in (False, True):
                snap = cv0.snapshot_db(src, ":memory:", running)
                self.assertEqual(snap.execute("select count(*) from t").fetchone()[0], 100)
                snap.close()
            con.close()


if __name__ == "__main__":
    unittest.main()
