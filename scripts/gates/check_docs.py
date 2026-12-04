#!/usr/bin/env python3
"""docs の機械の検査（docs/README.md「書き方のルール」の写しではなく、その判定）。

落とすもの:
  1. リンク切れ（相対パスのリンク。URL と節 `#…` だけのリンクは見ない。コードブロックの中は見ない）
  2. docs/README.md から辿れない .md（孤児）
  3. ファイル名の規則違反（NN-kebab-case.md・README.md・ADR の NNNN-kebab-case.md・spec の 3 ファイル）
  4. 冒頭 8 行に `状態:` の行が無い・値が語彙の外

使い方: python3 scripts/gates/check_docs.py [リポジトリの根]（既定はこのファイルから求める）
"""
from __future__ import annotations

import re
import sys
from collections.abc import Iterable
from pathlib import Path

ENTRY = Path("docs/README.md")
STATUS_HEAD_LINES = 8
DOC_STATUSES = ("current", "確定", "ドラフト", "生成物")
ADR_STATUSES = ("提案", "採用", "置き換え済み")
SPEC_FILES = ("requirements.md", "design.md", "tasks.md")

LINK = re.compile(r"\]\(([^)\s]+)\)")
FENCE = re.compile(r"^\s*```")
NAME_NUMBERED = re.compile(r"^\d{2}-[a-z0-9]+(-[a-z0-9]+)*\.md$")
NAME_ADR = re.compile(r"^\d{4}-[a-z0-9]+(-[a-z0-9]+)*\.md$")
STATUS_LINE = re.compile(r"^状態:\s*(\S+?)(?:（|\(|\s|$)")


def _without_code_blocks(text: str) -> Iterable[str]:
    in_fence = False
    for line in text.splitlines():
        if FENCE.match(line):
            in_fence = not in_fence
            continue
        if not in_fence:
            yield line


def _local_targets(doc: Path) -> Iterable[tuple[str, Path]]:
    for line in _without_code_blocks(doc.read_text(encoding="utf-8")):
        for raw in LINK.findall(line):
            if "://" in raw or raw.startswith(("#", "mailto:")):
                continue
            path_part = raw.split("#", 1)[0]
            if path_part:
                yield raw, (doc.parent / path_part).resolve()


def _is_adr(rel: Path) -> bool:
    return rel.parts[:2] == ("docs", "adr") and rel.name != "README.md"


def _name_error(rel: Path) -> str | None:
    name = rel.name
    if name == "README.md":
        return None
    if _is_adr(rel):
        return None if NAME_ADR.match(name) else f"ファイル名: {rel}（ADR は NNNN-kebab-case.md）"
    if rel.parts[:2] == ("docs", "specs"):
        return None if name in SPEC_FILES else f"ファイル名: {rel}（spec は {', '.join(SPEC_FILES)}）"
    return None if NAME_NUMBERED.match(name) else f"ファイル名: {rel}（NN-kebab-case.md か README.md）"


def _status_error(root: Path, rel: Path) -> str | None:
    head = (root / rel).read_text(encoding="utf-8").splitlines()[:STATUS_HEAD_LINES]
    allowed = ADR_STATUSES if _is_adr(rel) else DOC_STATUSES
    for line in head:
        match = STATUS_LINE.match(line)
        if match:
            value = match.group(1)
            return None if value in allowed else f"状態: {rel} の値「{value}」は語彙の外（{' / '.join(allowed)}）"
    return f"状態: {rel} の冒頭 {STATUS_HEAD_LINES} 行に `状態:` の行が無い"


def _reachable(root: Path, entry: Path) -> tuple[set[Path], list[str]]:
    seen: set[Path] = set()
    errors: list[str] = []
    stack = [entry.resolve()]
    while stack:
        doc = stack.pop()
        if doc in seen:
            continue
        seen.add(doc)
        for raw, target in _local_targets(doc):
            if not target.exists():
                errors.append(f"リンク切れ: {doc.relative_to(root)} → {raw}")
            elif target.suffix == ".md" and target.is_relative_to(root / "docs"):
                stack.append(target)
    return seen, errors


def check(root: Path) -> list[str]:
    root = root.resolve()
    entry = root / ENTRY
    if not entry.exists():
        return [f"入口が無い: {ENTRY}"]
    seen, errors = _reachable(root, entry)
    for doc in sorted((root / "docs").rglob("*.md")):
        rel = doc.relative_to(root)
        if doc.resolve() not in seen:
            errors.append(f"入口から辿れない: {rel}（{ENTRY} かその下の目次に 1 行足す）")
        errors.extend(e for e in (_name_error(rel), _status_error(root, rel)) if e)
    return errors


def main(argv: list[str]) -> int:
    root = Path(argv[1]) if len(argv) > 1 else Path(__file__).resolve().parents[2]
    errors = check(root)
    for error in errors:
        print(error, file=sys.stderr)
    if errors:
        print(f"check_docs: {len(errors)} 件の違反", file=sys.stderr)
        return 1
    print("check_docs: ok")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
