# docs — ドキュメント目次

learning-laravel-go の学習ノートと開発の決まり。**このページが docs の唯一の入口**で、`docs/` の全ファイルはここから辿れる（`make check` が機械で確かめる）。
状態: current（docs の全 .md の目次。足したら 1 行足す）

## learn/ — Laravel を知っている人のための Laravel Go 入門（上から順に読む）

正は公式 docs（https://laravel.com/go/docs/installation から辿れる英語の docs）。ここはそれを Laravel との対比で日本語にまとめたもの。各ノートの冒頭の「出典」から原文へ飛べる。

01〜07 を全文照合した版は v0.2.0（go.mod は v0.5.0。変わった所は 08 にまとめた）。Web 版は最新を表示するので、手元の go.mod の版と食い違ったら、その版に同梱の docs（`$(go env GOMODCACHE)/go.laravel.com@<版>/docs/`）を正にする。

1. [01-what-is-laravel-go.md](learn/01-what-is-laravel-go.md) — 何者か・何が入っているか・PHP 版と根本的に違う 5 点・動かし方
2. [02-php-to-go.md](learn/02-php-to-go.md) — context・エラーの戻り値・常駐プロセス・一覧への登録。Laravel の部品との対応表と Go の言葉
3. [03-structure-and-lifecycle.md](learn/03-structure-and-lifecycle.md) — ディレクトリ構成・起動の順番・1 本の要求の流れ（図）
4. [04-http.md](learn/04-http.md) — ルート・ハンドラ・検証・応答・Inertia・認可
5. [05-models-and-database.md](learn/05-models-and-database.md) — モデル・問い合わせ・書き込み・migration・seed
6. [06-async.md](learn/06-async.md) — task・`r.Background`・queue・workflow の使い分け
7. [07-testing.md](learn/07-testing.md) — `go test` の機能テストと DB の扱い
8. [08-lessons-from-matchday.md](learn/08-lessons-from-matchday.md) — Matchday を作って分かったこと（workflow・生中継・画面の落とし穴と、v0.5.0 で変わった所）

## development/ — 開発の決まり
- [01-dna.md](development/01-dna.md) — 五原則と停止条件（`make check`）
- [02-roadmap.md](development/02-roadmap.md) — 全体図とマイルストーン（M0〜M3）
- [03-m2-voxel-world.md](development/03-m2-voxel-world.md) — M2 の設計: みんなで積む 3D ボクセルの世界（全体図・データ・マイルストーンごとの詳しい設計 M2-1〜M2-4。実装は保留）
- [04-m3-matchday.md](development/04-m3-matchday.md) — M3 の設計: Matchday（workflow が進行する架空トーナメントの速報盤。全体図・データ・画面・M3-1〜M3-6 の詳しい設計）

## adr/ — 意思決定の記録
- [README.md](adr/README.md) — ADR の一覧と起票の作法

## 書き方のルール

- **1 つのことは 1 か所にだけ書き、ほかからはリンクする。**
- ファイル名は `NN-kebab-case.md` か `README.md`（ADR は `NNNN-kebab-case.md`）。**ファイルを足したら、このページに 1 行足す。**
- **冒頭の 1 文で何の文書かを言い、8 行以内に `状態:` の行**を置く —— `current`＝実物と照合済み ／ `確定`＝決定でロック ／ `ドラフト`＝未確定を含む ／ `生成物`＝コマンドが作る。
- 結論が先、理由が後。用語は初出で説明する。わからないことは推測で埋めず「未確定」と書く。

リンク切れ・入口から辿れない .md・ファイル名・`状態:` の行は `scripts/gates/check_docs.py`（`make check`）が落とす。
