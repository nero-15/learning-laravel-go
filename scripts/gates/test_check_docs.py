"""check_docs.py のテスト。`python3 -m unittest discover -s scripts/gates` で流す。"""
from __future__ import annotations

import tempfile
import unittest
from pathlib import Path

from check_docs import check

OK_HEAD = "# 題\n\n説明。\n状態: current\n"


def write(root: Path, rel: str, body: str) -> None:
    path = root / rel
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(body, encoding="utf-8")


class CheckDocsTest(unittest.TestCase):
    def setUp(self) -> None:
        self._tmp = tempfile.TemporaryDirectory()
        self.root = Path(self._tmp.name)

    def tearDown(self) -> None:
        self._tmp.cleanup()

    def test_clean_tree_passes(self) -> None:
        write(self.root, "docs/README.md", OK_HEAD + "[a](development/01-a.md)\n")
        write(self.root, "docs/development/01-a.md", OK_HEAD + "[戻る](../README.md)\n")
        self.assertEqual(check(self.root), [])

    def test_broken_link_fails(self) -> None:
        write(self.root, "docs/README.md", OK_HEAD + "[x](development/99-missing.md)\n")
        errors = check(self.root)
        self.assertTrue(any("リンク切れ" in e for e in errors), errors)

    def test_orphan_fails(self) -> None:
        write(self.root, "docs/README.md", OK_HEAD)
        write(self.root, "docs/development/01-a.md", OK_HEAD)
        errors = check(self.root)
        self.assertTrue(any("辿れない" in e and "01-a.md" in e for e in errors), errors)

    def test_missing_status_fails(self) -> None:
        write(self.root, "docs/README.md", "# 題\n\n本文だけ\n")
        errors = check(self.root)
        self.assertTrue(any("状態:" in e for e in errors), errors)

    def test_unknown_status_fails(self) -> None:
        write(self.root, "docs/README.md", "# 題\n状態: いい感じ\n")
        errors = check(self.root)
        self.assertTrue(any("状態:" in e for e in errors), errors)

    def test_bad_file_name_fails(self) -> None:
        write(self.root, "docs/README.md", OK_HEAD + "[x](development/Notes.md)\n")
        write(self.root, "docs/development/Notes.md", OK_HEAD)
        errors = check(self.root)
        self.assertTrue(any("ファイル名" in e for e in errors), errors)

    def test_adr_and_spec_names_and_status_vocab(self) -> None:
        write(self.root, "docs/README.md", OK_HEAD + "[a](adr/0001-x.md) [s](specs/post/requirements.md)\n")
        write(self.root, "docs/adr/0001-x.md", "# ADR\n\n状態: 採用（2026-12-05）\n")
        write(self.root, "docs/specs/post/requirements.md", "# r\n状態: ドラフト\n")
        self.assertEqual(check(self.root), [])

    def test_links_outside_docs_and_urls_are_checked_or_skipped(self) -> None:
        write(self.root, "CLAUDE.md", "x")
        write(
            self.root,
            "docs/README.md",
            OK_HEAD + "[c](../CLAUDE.md) [u](https://example.com) [s](#節) [g](../nope.md)\n",
        )
        errors = check(self.root)
        self.assertEqual(len(errors), 1, errors)
        self.assertIn("nope.md", errors[0])

    def test_links_in_code_blocks_are_ignored(self) -> None:
        write(self.root, "docs/README.md", OK_HEAD + "```\n[x](nope.md)\n```\n")
        self.assertEqual(check(self.root), [])


if __name__ == "__main__":
    unittest.main()
