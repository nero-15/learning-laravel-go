# 07. テスト

Laravel の機能テスト（`$this->get(...)->assertOk()`）に慣れた人向けに、Laravel Go のテストの書き方と流し方。
状態: current（公式 docs v0.2.0 と照合済み）
出典: [testing](https://laravel.com/go/docs/testing)・[development](https://laravel.com/go/docs/development)

## 結論

- テストは**ふつうの Go のテスト**。`go test ./...` で流す（PHPUnit も Pest も無い）。
- 置き場は `tests/feature/`（パッケージ名 `feature_test`）。`tests.New(t)` で、**本番と同じ `bootstrap.Options` から組んだアプリ**とクライアントを得る。
- **テストごとに別のアプリと別の DB** になる。グローバルな状態が無いので、テストは並列に流れる。
- 大半は「要求を送って応答を確かめる」形で書く。それでルート・ミドルウェア・ハンドラをまとめて確かめられる。

## 最小のテスト

```go
package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK()
}
```

関数名は `Test` で始め、ファイル名は `_test.go` で終える（Go の決まり）。サーバーを立てずに、要求をアプリに直接通す。

## Laravel の書き方との対応

| Laravel（PHP） | Laravel Go |
|---|---|
| `$this->get('/')->assertOk()` | `client.Get("/").AssertOK()` |
| `$this->post('/posts', [...])` | `client.Post("/posts", url.Values{"title": {"Hello"}})`（フォームとして送る） |
| `$this->postJson(...)` | `client.PostJSON("/api/users", map[string]any{...})` |
| `User::factory()->create()` | `user := client.Create(factories.User)` |
| `$this->actingAs($user)` | `client.ActingAs(&user)` |
| `->assertRedirect('/x')` | `.AssertRedirect("/x")`（リダイレクトは追いかけ、その先のページも続けて確かめられる） |
| `->assertSessionHasErrors('email')` | `client.From("/register").Post(...).AssertRedirectBackWithErrors("email")` |
| `->assertInertia(fn ...)` | `.AssertInertia("Users/Show").AssertProp("user.name", "Taylor").AssertPropMissing("user.password")` |
| `assertDatabaseHas` | `client.AssertDatabaseHas("imports", db.Values{"id": 7, "status": "failed"})` |
| `RefreshDatabase` トレイト | `tests.New` に最初から入っている `laraveltest.RefreshDatabase` |
| `Mail::fake()`・`Queue::fake()` | `mailtest.New(client)`・`queuetest.New(client)` など（アサーションは `emails.AssertSent[mails.OrderConfirmed]()` のように型で指す） |
| `$this->travel(...)` | 時刻を進める補助がある（公式 docs [testing](https://laravel.com/go/docs/testing) の Time travel） |

## DB はどうなるか

- テストは `DATABASE_URL` の開発用 DB を**使わない**（開発のデータを壊さないため）。
- **PostgreSQL・MySQL**: テストのパッケージごとに、番号つきのコピー（`laravel_test_1`・`laravel_test_2` …）を作って使う。だから DB の利用者に**DB を作る権限**が要る。
- **SQLite**: クライアントごとにメモリ上の新しい DB を使う。DB のサーバーは要らない。
- DB を使わないアプリなら、`tests/tests.go` から `RefreshDatabase` を外せばよい。
- 共通の行（ロールなど）は `laraveltest.SeedOnce` で、コピーごとに 1 回だけ入れられる。

`tests/tests.go` の `New` は、テスト用の環境変数（キャッシュ・セッションはメモリ、queue は `sync`、メールはログ など）をまとめて設定している。全テストに共通の上書きはここに書き、各テストには「そのテストで変えるもの」だけを書く。

## 要求を通さずに確かめる

- **計算だけの関数**（送料の計算など）は、アプリが要らない。同じパッケージに、ふつうの Go のテストを置く。
- **ctx を取る関数**（listener・モデルの hook・job の中身など）は、`client.Context()` を渡して直接呼ぶ。クライアントのアプリ・偽物・トランザクションがそのまま効く。
- **外部のサービス**は、`services` のフィールドをテストのアプリでだけ偽物に差し替えられる（公式 docs [testing](https://laravel.com/go/docs/testing) の Replacing dependencies）。アプリはテストごとに別なので、元に戻す手間が無い。

## 流し方

```shell
go test ./...                                  # 全部
go test ./tests/feature -run TestPosts         # 1 つのパッケージ・名前で絞る
go test -count=1 ./...                         # キャッシュを使わず流し直す（.env や外の状態を変えたとき）
```

Go は、ファイルが変わっていなければ前回の合格を覚えていて流さない。`.env` を変えたときは `-count=1` を付ける。

提出前の確かめ（公式の `development.md` が勧めるもの）: `go test ./...`・`gofmt -w .`・`go vet ./...`・`npm run types:check`・`npm run check`。このリポジトリでは `make check` にまとめる（M1 から）。

## ここまで読んだら

[docs/README.md](../README.md) に戻り、M1（雛形を動かす）へ。実物のコードを読むと、ここまでの話が全部つながる。
