@AGENTS.md

# Claude Code Configuration — learning-laravel-go

## Project Overview
**Laravel Go**（https://laravel.com/go 。Laravel チームが作った Go のフルスタックの枠組み・β版）を学びながら、1 つのアプリを作るリポジトリ。
オーナーは PHP の Laravel に詳しく、Laravel Go は初めて。説明は「Laravel ではこう → Laravel Go ではこう」の対比で書く。

入口は [docs/README.md](docs/README.md)。規則の本文はリンク先が正で、ここには写さない。

## THE Standard: Laravel Go の作法
- コードの形は Laravel Go の生成物と公式 docs に従う（[ADR-0001](docs/adr/0001-laravel-go-conventions-first.md)）。独自の層を足さない。
- **docs の正は公式 docs** https://laravel.com/go/docs/installation 。Web 版は最新を表示するので、go.mod の版で確かめるときは同梱の Markdown（`$(go env GOMODCACHE)/go.laravel.com@<版>/docs/`）を読む。記憶や推測で API を書かない。

## コードの DNA
**美しい・一か所・最短・最速・低コスト**。正は [docs/development/01-dna.md](docs/development/01-dna.md)。停止条件は `make check`。

## Notes
- Conventional commits（feat/fix/docs/chore/refactor/test/perf/ci）。`main` へ直接コミットしない・force push しない。
- 明示の指示なしに DELETE / TRUNCATE / DROP / UPDATE を流さない。秘密は `.env`（コミットしない）。
