# ADR-0004: UI の部品は UI SDK の go-react kit を使う

状態: 採用（2026-12-05）

## 背景

- M3（Matchday）は外枠・カード・ダイアログ・通知など、部品の数が多い。手で作ると、部品という独自の層が育つ。
- [shadcn/laravel-starter-kits](https://github.com/shadcn/laravel-starter-kits) の `go-react` は、Laravel Go の雛形（`laravel new --go`）に UI SDK の部品を足したもの。`tsconfig.json` と `vite.config.ts` はこのリポジトリと同じ内容。

## 決定

1. 部品は go-react kit の 26 個（`resources/js/components/ui/`）・`hooks/use-flash-toast.ts`・`hooks/use-mobile.tsx`・`lib/utils.ts`・`components.json`・`resources/css/app.css` を**そのまま**置く（2026-12-05 の commit `ff806c1` から写した）。**手を入れない**。上げるときは写し直す。
2. 版は固定する: `@ui-sdk/core`・`@ui-sdk/react` は `0.1.0-beta.24`、`shadcn` は `4.24.1`（`app.css` が `shadcn/tailwind.css` を読むので要る）。上げるときは 1 PR。
3. 外枠（`layouts/app-layout.tsx`）は kit の PHP 版（`php-react`）の作りを手本に、ログインの部分を除いて 1 ファイルに書く。
4. kit に無い部品（表など）は、UI SDK に部品があればそれを使い、無ければ素の要素に Tailwind を当てる。自作の部品の層を作らない。

## 結果

- 得るもの: 公式の雛形の fork なので [ADR-0001](0001-laravel-go-conventions-first.md) と矛盾しない。明・暗の表示とサイドバーが最初から揃う。
- 失うもの: β 版への依存。画面の最初の JS が約 600 KB（gzip 約 200 KB）になる（UI SDK と外枠。ページ自身は 1〜2 KB ずつ分かれる）。
