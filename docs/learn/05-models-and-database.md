# 05. モデル・問い合わせ・migration

Eloquent に慣れた人向けに、Laravel Go の ORM（モデル）・クエリビルダー・migration・seed の書き方と、Eloquent との違い。
状態: current（公式 docs v0.2.0 と照合済み）
出典: [models](https://laravel.com/go/docs/models)・[model-relationships](https://laravel.com/go/docs/model-relationships)・[queries](https://laravel.com/go/docs/queries)・[migrations](https://laravel.com/go/docs/migrations)・[seeding](https://laravel.com/go/docs/seeding)

## 結論

- モデルは**素の struct**。基底クラスもコード生成も無い。
- 操作は**モデルのメソッドでなく、`model` パッケージの関数**にモデルを渡す（`$post->save()` → `model.Create(ctx, &post)`）。
- リレーションは **`With` で明示して読む**。`$post->user` を触ったら勝手に問い合わせる、ということは無い。
- migration は**前に進むだけ**（`down` が無い）。
- 対応 DB は PostgreSQL（既定）・MySQL・MariaDB・SQLite。

## モデル

```go
// models/post.go
type Post struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	Title       string     `json:"title"`
	Body        *string    `json:"body"`                 // ポインタ = NULL を許す列
	Votes       int64      `json:"votes" db:",default"`  // DB の既定値を使う列
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	User     *User     `json:"user,omitzero" model:"belongs_to"` // リレーション（列ではない）
	Comments []Comment `json:"comments,omitzero" model:"has_many"`
}
```

| Eloquent | Laravel Go |
|---|---|
| `$table` | 型名を snake_case の複数形に（`BlogPost` → `blog_posts`）。変えるなら `TableName() string` |
| 列名 | フィールド名を snake_case に（`UserID` → `user_id`）。変えるなら `db:"is_admin"` |
| `$casts` | **Go の型そのもの**。`numeric.Decimal`（金額）・`date.Date`・`uuid.UUID`・`db.JSON[T]`・`crypt.Encrypted[T]`（暗号化の列）など |
| `$hidden` | `json:"-"`（JSON・Inertia に出さない） |
| `$fillable` | 無い。フォームの struct を検証してから、自分でモデルに詰める |
| nullable | ポインタ型（`*string`）。NULL は `nil` |
| 列の既定値 | `db:",default"` を付けると、ゼロ値のとき INSERT から外して DB の既定値を使い、保存後に読み戻す |
| 主キー | `int64` なら DB が振る。`uuid.UUID` なら v7 の UUID を作る。`db:",ulid"` で ULID も |

> **ゼロ値の罠**: Go の struct は未設定でも `""` や `0` が入っている（ゼロ値）。`model.Create` は既定では全列を書くので、DB に既定値がある列に `db:",default"` を付け忘れると、既定値が `""` で上書きされる。

## 読む

```go
posts, err := model.Query[models.Post]().
	WhereGt("votes", 100).
	WhereNotNull("published_at").
	With("user").            // eager load（N+1 にならない: リレーション 1 つにつき問い合わせ 1 回）
	Latest("published_at").
	Get(r)                   // 最後に ctx を渡して実行。0 件なら nil でなく空のスライス（JSON で [] になる）
```

| Eloquent | Laravel Go |
|---|---|
| `Post::find(1)` | `model.Find[models.Post](ctx, 1)` |
| `->first()` / `->sole()` | `.First(ctx)` / `.Sole(ctx)` |
| `->with('user')` | `.With("user")`（リレーションの名前は `json` タグと同じ） |
| ルートモデル結合 | `model.FromRoute[models.Post](r, "post")`（`With` と組むなら `model.Query[...]().With(...).FromRoute(r, "post")`） |
| `->paginate()` | ページングの関数がある（公式 docs [pagination](https://laravel.com/go/docs/pagination)） |
| ローカルスコープ | `func Popular(q *model.Builder[Post]) *model.Builder[Post]` を書き、`.Scope(models.Popular)` |
| `->chunkById()` / `->lazyById()` | `.ChunkByID(...)` / `.LazyByID(...)` |
| `DB::table('users')` | `db.Table("users").Count(ctx)` |

`where('votes', '>', 100)` の代わりに `WhereGt` のように**比較ごとに名前のある関数**がある（`Where("col", "=", v)` の形もある）。

## 書く

```go
post := models.Post{Title: form.Title, UserID: user.ID}
err := model.Create(r, &post)                                  // INSERT。ID などが post に入る
err = model.Update(r, &post, db.Values{"title": form.Title})   // 指定した列だけ UPDATE
err = model.Delete(r, &post)                                   // DELETE
deleted, err := model.Destroy[models.Post](r, ids...)          // 主キーでまとめて削除（hook も流れる）
```

- トランザクション: `db.Transaction(ctx, func(ctx context.Context) error { ... })`。**中では渡された `ctx` を使う**（それがトランザクションを運ぶ）。
- **hook**: `Creating` などのポインタのメソッドをモデルに書くと、1 件の書き込みの前に流れる（エラーを返せば書き込みを止める）。Eloquent の observer / イベントに当たるモデルのイベントもある。
- 論理削除: 列を作る `table.SoftDeletes()` はある。ただし公式 docs の [models](https://laravel.com/go/docs/models)に、`SoftDeletes` トレイトのような**自動の絞り込みの説明は見当たらない**（未確定。使うときに確かめる）。

## migration

```go
// database/migrations/2026_11_10_120000_create_posts_table.go
func createPostsTable(ctx context.Context) error {
	return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.Timestamp("published_at").Nullable()
		table.Timestamps()
		table.Index("user_id", "published_at")
	})
}
```

- `laravel make:migration create_posts_table` で作る。**`database/migrations/migrations.go` の `All` への登録まで自動**でやる。
- migration は**バイナリに入る**。本番のサーバーにソースが無くても `./app migrate` で流せる。
- 1 本ごとにトランザクションで流れる。PostgreSQL・SQLite なら失敗しても途中の変更は残らない。**MySQL・MariaDB は表の変更で勝手に確定する**ので、1 本に表の変更を 1 つだけにする。
- **`down` も rollback も無い**。戻すときは「列を消す」新しい migration を書く。一度共有・本番で流したものは、書き換えも改名もしない（書き換えたものは流れず、改名したものは 2 回流れる）。手元で、まだ外に出していないものだけは直して `migrate:fresh` で作り直してよい。
- 枠組みの表（cache・jobs・sessions・workflow など）は、`queue.CreateTables` のような関数をそのまま migration の `Run` に置ける。

## seed と factory

- seeder は名前つきの関数で、`database/seeders/seeders.go` の一覧に並べる。`laravel db:seed` で一覧を順に流す。seeder の `ctx` はトランザクションを運ぶ。
- factory は `database/factories/`。テストでも seed でも使う。

## 次に読む

[06-async.md](06-async.md) — 並行処理・queue・workflow（Go らしさが一番出るところ）。
