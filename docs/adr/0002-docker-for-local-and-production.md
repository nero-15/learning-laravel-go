# ADR-0002: 手元の環境も本番のイメージも Docker で作る

状態: 採用（2026-12-05）

## 背景

- Laravel Go の公式の既定と推奨は PostgreSQL（本番と同じ DB で開発する）。PostgreSQL を手元に直接入れると、手元の環境が汚れ、人によって版が揃わない。
- 本番は単一バイナリと `public/`・`storage/` を置いて動かす（公式 docs の [deployment](https://laravel.com/go/docs/deployment)）。この形はそのままコンテナにできる。
- Docker なら Go と Node も手元の版に縛られず、最新を固定して使える。

## 決定

1. **DB は Docker の PostgreSQL 17**（`compose.yaml`）。127.0.0.1 だけで待ち受け、データは volume に置く。
2. **アプリは本番と同じイメージで Docker でも動かす**（`Dockerfile`）: Node で画面の資産 → Go で単一バイナリ → distroless（シェルも管理者も無い）の実行イメージ。compose は DB → `migrate --force` → app / queue worker / scheduler の順に立てる。
3. **版は細かい番号まで固定する**: Go 1.27.4・Node 26.14.0（いまの最新の LTS）・PostgreSQL 17。上げるときは 1 PR で。
4. **コードを書くときのホットリロードは手元の `laravel dev`**（DB だけ Docker）。速さを優先し、手元に要るのは Go・Node・Laravel CLI だけにする。

## 結果

- 得るもの: `make up` だけで、手元に Docker しか無くても全部が立つ。本番と同じイメージを毎日動かすので、本番で初めて壊れることが減る。イメージは約 36MB。
- 失うもの: Docker Desktop がメモリを使う。使わないときは `make down` で止める。
