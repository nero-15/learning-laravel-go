# 停止条件の正は docs/development/02-loop-engineering.md「停止条件」。ここはその実行だけ。
.DEFAULT_GOAL := help
SHELL := /bin/sh

HAS_GO   := $(wildcard go.mod)
HAS_NODE := $(wildcard package.json)

.PHONY: help setup check verify docs-check gates-test go-check node-check env up dev down down-volumes logs chaos

help: ## このヘルプ
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-12s %s\n", $$1, $$2}'

setup: ## git のフックを有効にする（クローンしたら 1 回）
	git config core.hooksPath .githooks
	@echo "core.hooksPath = .githooks"

env: ## .env を作り APP_KEY を入れる（無ければ。Docker の中で生成するので手元に Go は要らない）
	@test -f .env || cp .env.example .env
	@if grep -q '^APP_KEY=$$' .env; then \
		key="$$(docker compose run --rm --no-deps -T app key:generate --show | tail -1)"; \
		test -n "$$key" || { echo "APP_KEY の生成に失敗" >&2; exit 1; }; \
		sed -i.bak "s#^APP_KEY=\$$#APP_KEY=$$key#" .env && rm -f .env.bak; \
		echo "APP_KEY を .env に入れた"; \
	fi

up: env ## 全部を Docker で立てる（本番と同じイメージ・http://localhost:8000）
	docker compose up -d --build --wait

dev: ## DB と Reverb だけ Docker で立て、手元の laravel dev で動かす（ホットリロード・http://127.0.0.1:8000）
	docker compose up -d --wait postgres reverb
	laravel dev

chaos: ## 大会の途中で worker を強制終了し、記録が壊れないことを確かめる（make up の後に）
	@scripts/chaos.sh

down: ## 止める（データは残る）
	docker compose down

down-volumes: ## 止めて DB のデータも消す
	docker compose down --volumes

logs: ## Docker のログを追う
	docker compose logs -f app queue scheduler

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

go-check: ## Go の整形・vet・テスト（go.mod があるとき。テスト用の DB は Docker で立てる）
ifneq ($(HAS_GO),)
	@docker compose up -d --wait postgres >/dev/null 2>&1 || { echo "go-check: Docker の postgres を立てられない（Docker は動いている？）" >&2; exit 1; }
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "gofmt: 整形されていないファイルがある" >&2; exit 1; }
	go vet ./...
	@test ! -f package.json || npm run build >/dev/null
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
