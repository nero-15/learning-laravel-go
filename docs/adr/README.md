# adr — 意思決定の記録

このリポジトリの設計上の決定（ADR = Architecture Decision Record）の一覧と、起票の作法。
状態: current（ADR を足したら 1 行足す）

## 一覧

- [0001-laravel-go-conventions-first.md](0001-laravel-go-conventions-first.md) — コードの形は Laravel Go の作法に従い、開発の決まりは最小限にする
- [0002-docker-for-local-and-production.md](0002-docker-for-local-and-production.md) — 手元の環境も本番のイメージも Docker で作る（PostgreSQL 17・Go 1.27.4・Node 26.14.0）
- [0003-matchday-as-the-capstone.md](0003-matchday-as-the-capstone.md) — 締めの成果物を Matchday（workflow が進行する架空トーナメントの速報盤）にする。M2 は保留のまま
- [0004-ui-sdk-go-react-kit.md](0004-ui-sdk-go-react-kit.md) — UI の部品は UI SDK の go-react kit を使う（版を固定・部品に手を入れない）
- [0005-laravel-go-v0-5-and-newsroom.md](0005-laravel-go-v0-5-and-newsroom.md) — v0.5.0 に上げ、多言語・AI の戦評（既定は 0 円の定型文）・機能フラグを足す

## 起票の作法

- ファイル名は `NNNN-kebab-case.md`。冒頭に `状態:`（提案 / 採用 / 置き換え済み）と日付。
- 節は「背景・決定・結果（得るもの / 失うもの）」。
- **本文は書き換えない。** 決定を変えるときは新しい ADR を立て、古い方の状態を「置き換え済み（ADR-NNNN）」にする。
