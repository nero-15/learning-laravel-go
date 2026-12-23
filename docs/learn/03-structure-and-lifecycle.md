# 03. ディレクトリ構成と要求の流れ

`laravel new --go` が作るアプリの、どこに何があるかと、起動から 1 本の要求が返るまでの流れ。
状態: current（公式 docs v0.2.0 と照合済み）
出典: [structure](https://laravel.com/go/docs/structure)・[lifecycle](https://laravel.com/go/docs/lifecycle)

## ディレクトリ構成

Laravel の `app/` の中身が、**リポジトリ直下の Go パッケージ**に並ぶ形。`go.mod` のモジュール名は常に `app` なので、`models/` は `app/models` として import する。

| 置き場 | 中身 | Laravel でいうと |
|---|---|---|
| `main.go` | 入口。`laravel.Run(bootstrap.Options())` の 1 行 | `public/index.php`・`artisan` |
| `bootstrap/app.go` | **アプリの組み立て**。ルート・DB のドライバ・サービス・ミドルウェア・各一覧（`migrations.All` など）をまとめる | `bootstrap/app.php`＋Service Provider |
| `routes/` | `web.go`（セッション・CSRF・Inertia つき）・`api.go`（状態なし・`/api` が前につく）・`channels.go`（ブロードキャストの購読の可否） | `routes/` |
| `handlers/` | ハンドラ。**資源ごとに 1 パッケージ**（`handlers/posts`）。最初は `welcome` だけ | `app/Http/Controllers` |
| `models/` | モデル。1 モデル 1 ファイル。最初は `User` | `app/Models` |
| `services/` | 自分のサービスの組み立て（[02-php-to-go.md](02-php-to-go.md) §1） | Service Provider |
| `commands/` | コンソールコマンド（`commands.go` の `All`）と**スケジュール**（`schedule.go`） | `app/Console`・`routes/console.php` |
| `events/`・`listeners/` | イベントの struct と、それに反応する関数（`listeners.go` の `All`） | `app/Events`・`app/Listeners` |
| `jobs/` | queue の job（`jobs.go` の `All`） | `app/Jobs` |
| `database/` | `migrations/`・`seeders/`・`factories/`・`schema/`（migration をまとめた dump） | `database/` |
| `resources/` | `js/pages/`（Inertia のページ）・`views/app.html`（土台の HTML）・`css/` | `resources/` |
| `public/` | 静的ファイルと Vite のビルド結果 | `public/` |
| `storage/` | アップロード・ログ | `storage/` |
| `tests/` | `tests.go`（テスト用にアプリを組む `tests.New`）・`feature/`（機能テスト） | `tests/` |

必要になったら足すパッケージ: `policies/`・`mails/`・`notifications/`・`features/`（機能フラグ）。名前は**中身の種類でなく、提供するもの**で付ける（`util` でなく `billing`）。`internal/` には入れない（このアプリを import する他のモジュールは無いので）。

> `resources/resources.go` が `resources/views` をバイナリに埋め込む。だから本番に置くのはバイナリ 1 つで済む（Vite のビルド結果 `public/build/` は別）。

## 起動の流れ

`laravel.Run(bootstrap.Options())` は、次の順にアプリを組み立てる（テストの `tests.New` も同じ `Options` から組むので、**テストは本番と同じアプリを動かす**）。

1. **設定**: `.env` と環境変数を読み、`Configure` 関数を流す。
2. **パッケージの登録**: 入れたパッケージが、ルート・ミドルウェア・migration などを足す。
3. **アプリの登録**: `Register` 関数 → 既定のミドルウェア → `Middleware` 関数 → `routes/` のルート。DB はここでは**まだつながない**（最初の問い合わせでつなぐ）。
4. **検査**: 環境変数の誤りや、同じ要求に答えるルートが 2 本あるなどの間違いを**全部まとめて表示して止まる**。要求を 1 本も受ける前に。
5. **サービス**: `services.New` を 1 回だけ呼ぶ。

その後、コマンド名が無ければ `serve`（`127.0.0.1:8000` で待ち受け）、あれば（`laravel migrate` など）そのコマンドを流す。

## 1 本の要求の流れ

```mermaid
flowchart TD
  A["ブラウザ"] --> K["カーネル<br/>要求 ID を振る・末尾の / を落とす<br/>context にアプリを入れる"]
  K -->|"/up"| H["死活の応答（ミドルウェアより前）"]
  K --> G["全体のミドルウェア<br/>セキュリティヘッダ・ホスト確認・CORS・入力の trim・メソッド偽装"]
  G --> R{"ルートを探す"}
  R -->|"パスは合うがメソッド違い"| E405["405"]
  R -->|"無い"| P["public/ のファイル → fallback ルート → 404"]
  R -->|"見つかった"| T["タイムアウト開始"]
  T --> MG["ルートファイルのグループ<br/>web: Cookie 復号・セッション・CSRF・認証・Inertia<br/>api: 最初は空"]
  MG --> MR["ルート個別のミドルウェア<br/>例 auth.Authenticate"]
  MR --> B["本文を読む（壊れている・大きすぎるならここで失敗）"]
  B --> HD["ハンドラ → *web.Response"]
  HD -->|"web.Fail(err) / panic"| ER["エラーを応答に描画"]
  HD --> OUT["ミドルウェアを逆順に戻る → 書き出す → r.AfterResponse → ログ"]
  ER --> OUT
```

Laravel と違って気をつける点:

- **ハンドラの前に本文を読み終えている。** だから `r.Validate` や `r.User` を、どの順で何回呼んでもよい。
- **ミドルウェアが失敗・panic しても、その要求がエラーになるだけ**で、サーバーは落ちない。
- **要求の context は終わる。** 利用者がページを閉じた・タイムアウト・応答を送り終えた、のどれかで取り消される。`r` を渡した DB の問い合わせはそこで止まる。だから**ハンドラの中の処理には必ず `r` を渡す**（自分の計算だけのループが長いなら `r.Err()` を見る）。
- 止めるとき（`SIGTERM`・Ctrl+C）は、新しい接続を断り、走っている要求や裏の処理を `SERVER_SHUTDOWN_TIMEOUT`（既定 20 秒）まで待つ。

## 次に読む

[04-http.md](04-http.md) — ルート・ハンドラ・検証・Inertia を書く。
