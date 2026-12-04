# 停止条件の正は docs/development/02-loop-engineering.md「停止条件」。ここはその実行だけ。
.DEFAULT_GOAL := help
SHELL := /bin/sh

HAS_GO   := $(wildcard go.mod)
HAS_NODE := $(wildcard package.json)

.PHONY: help setup check verify docs-check gates-test go-check node-check

help: ## このヘルプ
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-12s %s\n", $$1, $$2}'

setup: ## git のフックを有効にする（クローンしたら 1 回）
	git config core.hooksPath .githooks
	@echo "core.hooksPath = .githooks"

check: gates-test docs-check go-check node-check ## 1 反復の停止条件
	@echo "check: 緑"

verify: check ## 節目の全体確認（本番ビルドまで）
ifneq ($(HAS_GO),)
	go build -o /dev/null .
endif
ifneq ($(HAS_NODE),)
	npm run build
endif
	@echo "verify: 緑"

docs-check: ## docs のリンク・孤児・ファイル名・状態の行
	@python3 scripts/gates/check_docs.py

gates-test: ## 検査スクリプト自身のテスト
	@python3 -m unittest discover -s scripts/gates -q

go-check: ## Go の整形・vet・テスト（go.mod があるとき）
ifneq ($(HAS_GO),)
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "gofmt: 整形されていないファイルがある" >&2; exit 1; }
	go vet ./...
	go test ./...
else
	@echo "go-check: go.mod が無いので飛ばす（M1 から有効）"
endif

node-check: ## 画面の検査と型（package.json があるとき）
ifneq ($(HAS_NODE),)
	npm run check
	npm run types:check
else
	@echo "node-check: package.json が無いので飛ばす（M1 から有効）"
endif
