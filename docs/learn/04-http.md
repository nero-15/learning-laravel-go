# 04. ルート・ハンドラ・検証・応答・Inertia

Laravel Go で HTTP の要求を受けて画面か JSON を返すまでを、1 つの資源（posts）を例に書く。
状態: current（公式 docs v0.2.0 と照合済み）
出典: [routing](https://laravel.com/go/docs/routing)・[handlers](https://laravel.com/go/docs/handlers)・[requests](https://laravel.com/go/docs/requests)・[validation](https://laravel.com/go/docs/validation)・[responses](https://laravel.com/go/docs/responses)・[inertia](https://laravel.com/go/docs/inertia)・[authorization](https://laravel.com/go/docs/authorization)

## ルート

```go
// routes/web.go
package routes

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/posts", posts.Index).Name("posts.index")
	route.Get("/posts/{post}", posts.Show).Name("posts.show")
	route.Post("/posts", posts.Store).Name("posts.store").Middleware(auth.Authenticate{})
}
```

PHP 版とほぼ同じ。違いは、ルートファイルが**関数**で、`route` を受け取って登録すること。

| やりたいこと | Laravel Go |
|---|---|
| グループ | `route.Prefix("/admin").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) { ... })` |
| まとめ方の別解 | `admin := route.Prefix("/admin")` と変数に取って `admin.Get(...)`（元の `route` は変わらない） |
| resource | `route.Resource("photos", routing.Resource{Index: photos.Index, Store: photos.Store, ...})`。設定したフィールドの分だけルートと名前（`photos.index` など）ができる |
| 画面を返すだけ | `route.Inertia("/pricing", "Pricing")`・`route.View("/about", "about", nil)` |
| URL を作る | `urls.Route(ctx, "posts.show", "post", &post)` |
| 一覧を見る | `laravel route:list` |
| `net/http` のハンドラをつなぐ | `route.Handle("/metrics", promhttp.Handler())`（Go の既存ライブラリをそのまま使える） |

## ハンドラ

Controller の代わりに、**資源ごとに 1 パッケージ**（`handlers/posts/posts.go`）にハンドラ関数を並べる。ルートファイルは `posts.Index`・`posts.Store` と読める。

```go
func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().Latest("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Posts/Index", inertia.Props{"posts": posts})
}

func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post") // ルートモデル結合。無ければ 404
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Posts/Show", inertia.Props{"post": post})
}
```

### 要求から読むもの

| 読みたいもの | 呼び方 | Laravel でいうと |
|---|---|---|
| ルートのモデル | `model.FromRoute[models.Post](r, "post")` | ルートモデル結合 |
| ログイン中の利用者 | `r.User[models.User]()`（未ログインなら nil） | `$request->user()` |
| 検証した本文 | `r.Validate[StorePost]()` | `$request->validated()` |
| 検証しない本文 | `r.Bind[T]()` | `$request->only(...)` |
| クエリ文字列 | `r.Query[PostFilters]()` | `$request->query()` |
| ルートの値（文字列） | `r.PathValue("post")` | `$request->route('post')` |
| セッション | `r.Session()`（web のルートだけ） | `session()` |
| 自分のサービス | `services.From(r)` | `app(...)` |

`r` は Go 標準の `*http.Request` を埋め込んでいるので、`r.Header`・`r.URL` も使える。ただし本文は `r.FormValue` で読まず `r.Validate` / `r.Bind` を使う（失敗したときに、利用者へ何が悪いかを返してくれるため）。

## 検証（FormRequest の代わり）

入力の形を **struct** で書き、`Rules()` で規則を付ける。

```go
type StorePost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *StorePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255), model.Unique[models.Post]()),
		rule.Field(&f.Body, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePost]()
	if err != nil {
		return web.Fail(err) // ブラウザ → 入力とエラーを持ってフォームへ戻る ／ JSON → 422
	}
	post := models.Post{Title: form.Title, Body: form.Body}
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("posts.show", "post", post.ID)
}
```

- 項目は**文字列でなくポインタ（`&f.Title`）で指す**。名前の打ち間違いはコンパイルで落ちる。エラーに出る名前は `json` タグから取る。
- **型の検査は規則に書かなくてよい**。`int` の項目に `abc` が来れば、それだけで「整数でない」エラーになる（ほかの規則は流れない）。
- `'unique:posts'` は `model.Unique[models.Post]()`、`'exists:...'` は `model.Exists`。

## 応答

| Laravel | Laravel Go |
|---|---|
| `response()->json($x)` | `web.JSON(x)`（struct は `json` タグで出る） |
| 201 / 204 | `web.Created(x)` / `web.NoContent()` |
| `view('about', [...])` | `web.View("about", map[string]any{...})` |
| `redirect()->route(...)` / `back()` | `web.RedirectRoute(...)` / `web.Back()` |
| `abort(403)` | `web.Abort(http.StatusForbidden)` |
| `Inertia::render(...)` | `inertia.Render("Posts/Show", inertia.Props{...})` |

## Inertia

Laravel の Inertia とほぼ同じ感覚で使える。`inertia.Render("Posts/Show", ...)` は `resources/js/pages/Posts/Show.tsx` を描く。

- **遅らせる props**: `inertia.Defer(posts.Get)` で、最初の描画を待たせず後から取りに来させる。`inertia.Lazy`・`inertia.Optional`（見えたら読む）もある。props の関数は ctx を受け取るので、問い合わせの `Get` をそのまま渡せる。
- **型つきの props**: `Component() string` を持つ struct を作り `inertia.RenderPage` で返すと、props の名前もコンパイル時に検査できる。
- **全ページ共通の値**: `bootstrap/app.go` の `share` 関数（アプリ名・フラッシュのメッセージが最初から入っている）。
- **フォーム**: `<Form>` / `useForm` から送り、ハンドラは検証 → 保存 → リダイレクト。PUT / PATCH / DELETE の後の 302 は、ミドルウェアが 303 に変えてくれる。外部の URL へ飛ばすときは `inertia.Location(url)`。
- **ライブの props**: `inertia.Live` で、イベントが起きたら props を更新できる（WebSocket の Reverb を使う）。

## 認可（Policy の代わり）

policy は **`auth.Ability` を返す関数**。登録は要らない。

```go
// policies/post.go
func UpdatePost(post *models.Post) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.ID == post.UserID)
	}
}

// ハンドラで（拒否なら 403）
if err := auth.Authorize(r, policies.UpdatePost(&post)); err != nil {
	return web.Fail(err)
}
```

`$this->authorize('update', $post)` の文字列 `'update'` が、関数そのものに変わった。名前の打ち間違いや、違う型のモデルを渡す間違いはコンパイルで落ちる。

## 次に読む

[05-models-and-database.md](05-models-and-database.md) — モデル・問い合わせ・migration。
