# 01. Laravel Go とは何か

Laravel Go が何で、PHP の Laravel と何が同じで何が違うのかを、Laravel を知っている人向けに 1 枚でつかむためのノート。
状態: current（公式 docs v0.2.0 と照合済み）
出典: [installation](https://laravel.com/go/docs/installation)・[development](https://laravel.com/go/docs/development)

## 一言でいうと

**Laravel の考え方と書き心地を、Go で作り直したフルスタックの枠組み**。Laravel チームが作っていて、公式の名前は「Laravel for Go」。

- いまは **β版**（このリポジトリは v0.5.0）。1.0 になるまでは、API や設定が壊れる変更もありうる。
- MIT ライセンスのオープンソース。本体は Go のモジュール `go.laravel.com`。
- Go 1.27 以上が要る。画面は Node.js（Vite）で作る。

PHP 版の移植というより、**「Laravel にあるもの一式を、Go の標準のやり方（`net/http`・`context`・エラーを値で返す）の上に組み直したもの」**と考えるとわかりやすい。

## 何が入っているか（Laravel の機能との対応）

ほぼ Laravel と同じものがそろっている。名前もだいたい同じ。

| 分野 | Laravel Go にあるもの |
|---|---|
| HTTP | ルーティング（グループ・名前付き・resource）・ミドルウェア・セッション・Cookie・CSRF・レート制限 |
| データ | ORM（struct のモデル・リレーション・factory）・クエリビルダー・migration・seeder・ページング・Redis |
| 画面 | **Inertia が標準**（React / Vue / Svelte）・Vite・HTML テンプレート |
| 利用者 | 認証（セッション）・メール確認・パスワードの再設定・ソーシャルログイン・認可（policy） |
| 裏の処理 | queue（database / Redis / SQS）・イベントとリスナー・スケジューラー・**durable workflow**・**task（並行処理）** |
| 通知 | メール・通知・Slack・SMS・ブロードキャスト（WebSocket の Reverb） |
| その他 | キャッシュ・ファイル保存（S3 互換）・HTTP クライアント・暗号化・ハッシュ・機能フラグ・全文検索・tracing（OpenTelemetry） |
| テスト | `go test` で動く機能テスト（HTTP を通す）・テストごとに新しい DB |

太字の 2 つ（workflow と task）は PHP の Laravel には無い（または形が違う）。Go らしさが一番出るところなので、[06-async.md](06-async.md) で扱う。

## PHP の Laravel と根本的に違う 5 点

細かい API の差より、**動き方の前提**が違う。ここを押さえると残りはすぐ読める。

| | Laravel（PHP） | Laravel Go |
|---|---|---|
| 1. 動き方 | 要求ごとに起動して捨てる（PHP-FPM） | **1 本のプロセスが常駐**して全要求をさばく。`go build` で**単一バイナリ**になる |
| 2. 依存の渡し方 | サービスコンテナと Facade（`Cache::get`・`app()`） | **`context.Context` に入れて渡す**。コンテナも Facade も無い |
| 3. 失敗の伝え方 | 例外を投げる | **エラーを戻り値で返す**（`if err != nil { return web.Fail(err) }`） |
| 4. 見つけ方 | ディレクトリを走査して自動で見つける（auto-discovery） | **自動では見つけない**。job・listener・command・migration は一覧（`All`）に書いて登録する |
| 5. 型 | 実行時にわかる | **コンパイル時にわかる**。検証の項目名・policy の名前・設定の名前を間違えると、ビルドが通らない |

それぞれの詳しい話は [02-php-to-go.md](02-php-to-go.md)。

## 1 本の処理の見た目

Laravel の Controller の `store` に当たるものはこう書く（公式 docs [handlers](https://laravel.com/go/docs/handlers) より）。

```go
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewPost]()          // FormRequest の validate
	if err != nil {
		return web.Fail(err)                    // 失敗したらフォームへ戻る（JSON の要求なら 422）
	}

	post := models.Post{Title: form.Title, Body: form.Body}
	if err := model.Create(r, &post); err != nil { // Post::create
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", "post", &post) // redirect()->route(...)
}
```

- ハンドラ（Controller のメソッドに当たる）は、すべて `func(r *web.Request) *web.Response` という同じ形。
- `r` は要求そのものであり、同時に `context.Context` でもある。だから `model.Create(r, ...)` のように DB の処理へそのまま渡せる。
- `[NewPost]` は Go のジェネリクス（型を引数に取る）。「この型に詰めて検証して」と言っている。

## どう動かすか

```shell
curl -fsSL https://laravel.com/install.sh | sh   # Laravel CLI（~/.laravel/bin に入る）
laravel new example-app --go                     # Go を選んで雛形を作る
laravel migrate                                  # migration（DB が無ければ作るか聞く）
laravel dev                                      # サーバー・queue worker・Vite を一度に起動
```

`php artisan xxx` に当たるのが `laravel xxx`。CLI はアプリをコンパイルしてからコマンドを流す。CLI が無い所では `go run . route:list` でも同じ。

本番は `npm run build` → `go build -o app .` → `./app` の単一バイナリ。死活の確認は `/up`。

> **注意**: Laravel Herd や Composer で入れた古い `laravel` コマンドと名前がぶつかる。`laravel --version` が `Laravel CLI` で始まるか確かめる。

## 次に読む

[02-php-to-go.md](02-php-to-go.md) — Laravel の頭を Go の頭に切り替える。
