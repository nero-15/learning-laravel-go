#!/bin/sh
# Claude Code の PostToolUse（Edit / Write）から呼ぶ: 書いた .go をその場で gofmt する。
# 整形だけの後追いコミットを無くす。失敗してもエージェントは止めない。
f="$(python3 -c 'import json,sys; print(json.load(sys.stdin).get("tool_input",{}).get("file_path",""))' 2>/dev/null)"
case "$f" in *.go) ;; *) exit 0 ;; esac
[ -f "$f" ] || exit 0
gofmt -w "$f" 2>/dev/null || echo "claude-gofmt-hook: gofmt に失敗: $f" >&2
exit 0
