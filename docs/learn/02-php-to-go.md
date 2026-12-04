# 02. Laravel の頭を Go の頭に切り替える

PHP の Laravel に慣れた人が Laravel Go で最初につまずく「前提の違い」と、Laravel の部品が Laravel Go で何になるかの対応表。
状態: current（公式 docs v0.2.0 と照合済み）
出典: [context](https://laravel.com/go/docs/context)・[services](https://laravel.com/go/docs/services)・[configuration](https://laravel.com/go/docs/configuration)・[structure](https://laravel.com/go/docs/structure)

## 結論（覚えるのは 4 つ）

1. **要るものは `ctx`（context）から取る。** コンテナも Facade も無い。関数の第 1 引数に `ctx context.Context` を取り、そこから DB・設定・サービスを引く。
2. **失敗は戻り値で返す。** ハンドラでは `return web.Fail(err)`。例外は無い。
3. **プロセスは常駐する。** 要求をまたいで生き残るものは、同時に何本もの goroutine から使われる。要求ごとの値（ログイン中の利用者など）をサービスのフィールドにしまわない。
4. **自動では見つけない。** job・listener・command・migration・workflow は `All` の一覧に書く。書き忘れた listener は**黙って呼ばれない**。

## 1. コンテナと Facade の代わりに context

Laravel では `Cache::get()` や `app(Billing::class)` のように、どこからでもグローバルに取り出せた。Laravel Go は**グローバルな状態を持たない**。代わりに、要求・job・コマンドのそれぞれに `context.Context`（Go 標準の「この処理の文脈」を運ぶ値）が渡され、そこにアプリが入っている。

```go
// ハンドラでは r が context
posts, err := model.Query[models.Post]().Latest("created_at").Get(r)

// ハンドラより下の関数は ctx を受け取る（job やコマンドからも呼べるように）
func (u *User) ProfileURL(ctx context.Context) (string, error) {
	return urls.Route(ctx, "users.show", "user", u.ID)
}
```

- 自分の関数の引数は `*web.Request` でなく **`context.Context`** にする。そうすれば job・コマンド・テストからも呼べる（公式 docs [context](https://laravel.com/go/docs/context)）。
- `context.Background()` を渡すと、アプリが入っていないので Laravel の関数は panic する（どの context を渡すべきかをメッセージで教えてくれる）。
- グローバルが無いので、**テストごとに別のアプリを組み立てて並列に流せる**。これが一番の利点。

### 自分のサービス（Service Provider の代わり）

外部 API のクライアントのように「起動時に 1 回作って使い回すもの」は、`services/services.go` の `Services` struct にフィールドを足し、`New` で組み立てる。取り出すときは `services.From(r)`。

```go
type Services struct {
	Billing *billing.Client
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{Billing: billing.NewClient(env.String("STRIPE_KEY", ""), "usd")}
}

// ハンドラで
invoices, err := services.From(r).Billing.Invoices(r)
```

`register()` / `boot()` に当たるのは `bootstrap/app.go` の `Configure`・`Register` など。DB・キャッシュ・メール・queue のような枠組みの部品はサービスに入れなくてよい（`db.Table(...)`・`mail.To(...)` のように、それぞれのパッケージの関数に ctx を渡して使う）。

> **常駐プロセスの注意**: サービスは全要求で共有される。だから同時に使っても安全な作りにし、要求ごとの値は引数で渡す（公式 docs [structure](https://laravel.com/go/docs/structure) の警告）。

## 2. 例外の代わりにエラーの戻り値

```go
post, err := model.FromRoute[models.Post](r, "post")  // findOrFail に当たる
if err != nil {
	return web.Fail(err)                              // 見つからなければ 404 のページ
}
```

| Laravel | Laravel Go |
|---|---|
| `throw` して Handler が描画 | `return web.Fail(err)` で Laravel が描画（エラーの種類で 404・422・500 などを決める） |
| `abort(403)` | `return web.Abort(http.StatusForbidden)` |
| `ModelNotFoundException` → 404 | `model.FromRoute` などのエラーをそのまま `web.Fail` へ → 404 |
| `ValidationException` → 戻る / 422 | `r.Validate` のエラーをそのまま `web.Fail` へ |

panic（Go の「想定外の事故」）もハンドラの中なら拾って 500 にしてくれる。ただし**自分で `go` で立てた goroutine の panic は拾われず、プロセス全体が落ちる**。裏で走らせたいときは `r.Background` か `task` を使う（[06-async.md](06-async.md)）。

## 3. 設定ファイルの代わりに .env と型つきの設定

- 新しいアプリには `config/*.php` に当たる**設定ファイルが無い**。ほとんどは `.env` の環境変数で決まる。
- 設定は `config.Config` という**型つきの struct** で読む（`config.From(r).App.Env`）。名前を打ち間違えるとコンパイルが通らない。
- 環境変数で表せない設定（2 つ目の DB など）は、`bootstrap/app.go` に `Configure` 関数を足して書く。
- `APP_ENV` が未設定なら **production 扱い**（PHP 版と逆の感覚なので注意）。

## 4. 自動発見の代わりに一覧

Laravel は `app/Jobs` や `app/Listeners` を走査して見つけてくれた。Laravel Go は `bootstrap.Options` に書かれたものだけを動かす。

```go
// jobs/jobs.go
var All = []any{
	store.FulfillOrder{},
}
```

| 一覧に書くもの | 書き忘れたら |
|---|---|
| job（`jobs.All`）・workflow（`workflows.All`）・command（`commands.All`）・migration（`migrations.All`）・機能フラグ | job は投入時にエラーで教えてくれる |
| listener（`listeners.All`） | **何も起きず、何も警告されない** |

`laravel make:job` や `make:migration` を使えば、一覧への追加まで自動でやってくれる。

## 部品の対応表

| Laravel（PHP） | Laravel Go | 置き場 |
|---|---|---|
| `php artisan` | `laravel`（または `go run .`） | — |
| `routes/web.php`・`api.php` | `routes/web.go`・`api.go`（api は `/api` が前につく） | `routes/` |
| Controller | ハンドラ関数 `func(r *web.Request) *web.Response`。資源ごとに 1 パッケージ（`handlers/posts` の `posts.Index`） | `handlers/` |
| FormRequest | `Rules()` を持つ struct ＋ `r.Validate[T]()` | ハンドラと同じパッケージ |
| Eloquent モデル | 素の struct（基底クラスもコード生成も無い） | `models/` |
| `Post::where(...)->get()` | `model.Query[models.Post]().WhereGt(...).Get(ctx)` | — |
| `$post->save()` | `model.Create(ctx, &post)`・`model.Update(ctx, &post, db.Values{...})`（関数にモデルを渡す） | — |
| migration の `up` / `down` | **`up` だけ**（前に進むだけ。戻すときは新しい migration を書く） | `database/migrations/` |
| Policy・Gate | `auth.Ability` を返す関数＋`auth.Authorize(r, policies.UpdatePost(&post))`（登録不要） | `policies/` |
| Service Provider・コンテナ | `services.Services`・`bootstrap/app.go` の `Register` | `services/`・`bootstrap/` |
| `config/*.php` | `.env`・`config.Config`・`Configure` 関数 | `bootstrap/app.go` |
| Blade | Inertia が標準。HTML テンプレートもある | `resources/` |
| Job | `Handle(ctx) error` を持つ struct | `jobs/` |
| Middleware | `func(r *web.Request, next web.Next) *web.Response`。**`middleware` パッケージは作らず、機能のパッケージに置く**（枠組みの `middleware` と名前がぶつかるため） | 機能ごと |
| PHPUnit / Pest | `go test`・`tests.New(t)` のクライアント | `tests/feature/` |

## Go の言葉（このノートで出てくるもの）

| 言葉 | 意味 |
|---|---|
| `context.Context` | 処理の文脈を運ぶ標準の値。取り消し（利用者がページを閉じた、時間切れ）も伝える |
| goroutine | Go の軽いスレッド。`go f()` で立つ |
| ジェネリクス `F[T]()` | 型を引数に取る関数。`model.Query[models.Post]()` は「Post の問い合わせ」 |
| struct タグ `` `json:"title"` `` | フィールドに付けるメモ。JSON の名前や DB の列の指定に使う |
| ポインタ `*string` | `nil` になれる。モデルでは **NULL を許す列**を表す |
| パッケージ | ディレクトリ 1 つ = パッケージ 1 つ。モジュール名が `app` なので、自分のパッケージは `app/models` のように import する |

## 次に読む

[03-structure-and-lifecycle.md](03-structure-and-lifecycle.md) — どこに何があり、要求がどう流れるか。
