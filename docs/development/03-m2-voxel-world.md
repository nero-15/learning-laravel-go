# 03. M2 の設計 — みんなで積む 3D ボクセルの世界

M2 で作るアプリの設計（何を作るか・全体図・データ・操作の流れ・マイルストーンごとの詳しい設計）。実装はしていない（オーナーの判断で設計までで止めている）。
状態: 確定（2026-12-05 オーナー承認。実装は保留。使う API は公式 docs v0.2.0 と vgpu 0.6.0 の資料で確かめ済み）

## 何を作るか

**ボクセル**は 3D のドット絵の「ドット」に当たる、立方体のブロックのこと（Minecraft の世界がボクセルでできている）。

ブラウザに 3D の箱庭が出て、開いた人がマスを選んで色つきのブロックを 1 個置ける。**ログインは無い**（誰でも置ける）。置いたブロックは、開いている全員の画面に**その場で**現れる。一定時間ごとに「シーズン」が終わり、その時点の世界を保存して真っさらからやり直す（r/place の 3D 版）。

### 決めた値

| 項目 | 値 | 置き場 |
|---|---|---|
| 世界の大きさ | 32 × 16 × 32 マス（x・y・z。y が高さ） | `world` パッケージの定数 |
| 連打の制限 | IP アドレスごとに 5 秒に 1 個 | ルートのミドルウェア |
| シーズンの長さ | 10 分（学ぶ間。`SEASON_MINUTES` で変えられる） | 環境変数 → `services` |
| 色 | 16 色のパレット（0〜15 の番号で持つ） | `world` パッケージ（Go）と `resources/js/world/palette.ts`（同じ表。M2-1 で片方から生成するか決める） |

## 画面の技術（FE）

**Inertia + React + WebGPU** の 1 本（htmx は使わない）。Inertia と 3D は役割が分かれていて、ぶつからない。

| 担当 | 中身 |
|---|---|
| Inertia | ページの取得・初期のデータ（いまのシーズンとブロック一覧）を props で渡す・ブロックを置く送信 |
| React | 画面の部品（色の選択・シーズンの残り時間・過去のシーズンの一覧） |
| WebGPU（`vgpu`） | 3D の描画。雛形の Welcome の地形と同じ道具。ブロックは `instances`（同じ立方体を位置と色だけ変えて一度に大量に描く）、カメラは `orbitRig`（回り込み・ズーム） |
| Echo + Reverb | 他人が置いたブロックを WebSocket で受け取り、3D の場面に足す |

> ブロックの受け取りに `inertia.Live`（イベントが来たら props を取り直す）は使わない。1 個置かれるたびに全ブロックを取り直すことになるため。イベントの中身（座標と色）を `useEchoPublic` で受けて、場面に 1 個だけ足す。

## 全体図

```mermaid
flowchart LR
  subgraph Browser["ブラウザ"]
    Page["Inertia ページ World<br/>React"]
    GPU["WebGPU の canvas<br/>instances・orbitRig"]
    Echo["Echo（useEchoPublic）"]
  end

  subgraph Docker["Docker（make up）"]
    App["app :8000<br/>ルート・検証・保存"]
    Queue["queue worker<br/>配送・workflow の前進・サムネイル"]
    Sched["scheduler<br/>毎分 StartOnce"]
    Reverb["reverb :8080<br/>WebSocket（手元専用）"]
    DB[("PostgreSQL 17")]
  end

  Page -->|"GET /（シーズンとブロック）"| App
  Page -->|"POST /blocks"| App
  App --> DB
  App -->|"BlockPlaced を積む"| Queue
  Queue -->|"配送"| Reverb
  Reverb -->|"WebSocket"| Echo
  Echo --> GPU
  Page --> GPU
  Sched -->|"RunSeason を一度だけ始める"| Queue
  Queue -->|"寝る → 締める → 次のシーズン"| DB
```

- Reverb は**手元の開発専用**（公式 docs [websockets](https://laravel.com/go/docs/websockets)）。本番に出すときは Laravel Cloud のマネージドの Reverb に向ける。
- Reverb の既定のポートが 8080 なので、`make up` のアプリは **8000 番に移す**（`make dev` と同じ番号。2 つは同時に立てない）。

## データ

| 表 | 列 | 索引・決まり |
|---|---|---|
| `seasons` | `id`・`started_at`・`ends_at`・`closed_at`（NULL = 進行中）・`thumbnail_path`（NULL 可）・`created_at`・`updated_at` | 進行中（`closed_at IS NULL`）は常に 1 つ以下。`(closed_at)` に索引 |
| `blocks` | `id`・`season_id`（`seasons` への外部キー・シーズンごと消える）・`x`・`y`・`z`・`color`（小さい整数）・`created_at` | **`Unique("season_id", "x", "y", "z")`**（同じマスに 2 個置けない）。この索引が `season_id` で引く検索も兼ねる |

1 シーズンのブロックは最大 32 × 16 × 32 = 16,384 個。初期の props で全部送っても数百 KB に収まるので、ページングはしない。

## マイルストーンごとの詳しい設計

1 マイルストーン = 1 PR。順番どおりに作る。

### M2-1 3D で見える

| 置き場 | 中身 |
|---|---|
| `database/migrations/` | `create_seasons_table`・`create_blocks_table`（`laravel make:migration`） |
| `models/season.go`・`models/block.go` | `Season`（`ClosedAt *time.Time`・`ThumbnailPath *string`）・`Block`（`Color int16`） |
| `world/world.go` | 大きさの定数・パレット・`CurrentSeason(ctx)`（進行中のシーズンを返す。無ければ作る —— 初回とテストのため） |
| `handlers/world/world.go` | `Show`: いまのシーズンと、そのブロック一覧を `inertia.Render("World", ...)` |
| `routes/web.go` | `route.Get("/", world.Show)`（Welcome と差し替える） |
| `database/seeders/` | 数十個のブロックを置く seeder |
| `resources/js/pages/World.tsx` | canvas と React の部品 |
| `resources/js/world/scene.ts` | vgpu の初期化・立方体のメッシュ・`instances({ capacity: 16384, attributes: { color: "float32x3" } })`・`orbitRig` のカメラ（ドラッグで回す・ホイールで寄る） |

テスト: `/` が `AssertInertia("World")` で、`season` と `blocks` の props を返す（seed したブロックが入っている）。

### M2-2 ブロックを置ける

| 置き場 | 中身 |
|---|---|
| `handlers/blocks/blocks.go` | `Store`: `r.Validate[PlaceBlock]()` → `world.CurrentSeason` → `model.Create`。`db.IsUniqueViolation(err)` なら `validation.Errors` に「もう置かれている」を足して `web.InvalidErrors`（422） |
| `PlaceBlock` | `X, Y, Z, Color *int`（**ポインタ**にして、送られていない項目を 0 と区別する）。規則は `rule.Required` と `rule.Between(0, 大きさ-1)`・色は `rule.Between(0, 15)` |
| `routes/web.go` | `route.Post("/blocks", blocks.Store).Middleware(middleware.ThrottlePer(1, 5*time.Second))`。ログインが無いので **IP アドレスごと**に数える（公式 docs [rate-limiting](https://laravel.com/go/docs/rate-limiting)） |
| `resources/js/world/pick.ts` | クリックした画面の位置 → 置くマス。vgpu に raycast（光線を飛ばして当たり判定）は無いので、カメラの状態（`orbitRig` の target・yaw・pitch・distance とレンズの fov）から光線を自分で作り、**ボクセルの格子を 1 マスずつ辿る**（DDA という定番の手法）。当たったブロックの面の手前のマス、何も無ければ床（y = 0）に置く。描画に依存しない純粋な関数にして `vp test` で確かめる |

テスト: 置ける（`AssertDatabaseHas`）・範囲外は 422・項目が無いと 422・同じマスは 422・5 秒以内の 2 回目は 429。`pick.ts` は真上・斜め・何も無い場合の単体テスト。

### M2-3 全員にすぐ出る

| 置き場 | 中身 |
|---|---|
| `events/block_placed.go` | `BlockPlaced{X, Y, Z, Color}`・`BroadcastOn()` は `broadcast.Public("world")` |
| `handlers/blocks` | 保存の後に `BlockPlaced` を発行（queue 経由で配る） |
| `compose.yaml` | `reverb` のサービス（同じイメージで `reverb:start`・`127.0.0.1:8080`）。`make dev` は postgres と reverb を Docker で立てる |
| `.env.example` | `BROADCAST_CONNECTION=reverb`・`REVERB_APP_ID / KEY / SECRET`（手元用のダミー値） |
| `Dockerfile` | `VITE_REVERB_*` は**画面のビルドのときに焼き込まれる**ので、資産の段に build 引数で渡す |
| npm | `@laravel/echo-react`・`laravel-echo`・`pusher-js`（公式 docs [broadcasting](https://laravel.com/go/docs/broadcasting) の手順）。`app.tsx` で `configureEcho({ broadcaster: 'reverb', namespace: false })` |
| `World.tsx` | `useEchoPublic('world', 'BlockPlaced', e => scene.add(e))` |

テスト: 置くと `BlockPlaced` が `world` に配られる（`broadcasttest.New(client).AssertBroadcasted[events.BlockPlaced]()`）。目視: 2 つのブラウザで、片方に置いたブロックがもう片方に即座に出る。

### M2-4 シーズンが回る

```go
// workflows/run_season.go
func (s RunSeason) Handle(run *workflow.Run) error {
	season, err := run.Step("open season", s.openSeason)        // 進行中が無ければ作る（あればそれを使う）
	if err != nil {
		return err
	}
	if err := run.SleepUntil(season.EndsAt); err != nil {     // 終わりの時刻まで寝る（worker は占有しない）
		return err
	}
	if err := run.Do("close season", s.closeAndOpenNext(season.ID)); err != nil { // 締めて、同じトランザクションで次を作る（空白の時間を作らない）
		return err
	}
	return run.Do("queue thumbnail", s.queueThumbnail(season.ID))
}
```

| 置き場 | 中身 |
|---|---|
| `workflows/` | `RunSeason`・`workflows.All`・`bootstrap/app.go` に登録・migration に `workflow.CreateTables` |
| `commands/schedule.go` | 毎分 `workflow.StartOnce(ctx, "season", RunSeason{})`。走っている run があれば何もしないので、worker が落ちても次の分に自然に立ち直る |
| `jobs/render_thumbnail.go` | 真上から見た 2D の PNG（各 x・z の一番上のブロックの色）を Go の `image/png` で作り、`public` ディスクに保存して `thumbnail_path` を書く。サーバーに GPU は要らない |
| `handlers/world` | 過去のシーズン（`closed_at` の新しい順・サムネイル）を props に足す |

workflow の規則（公式 docs [workflows](https://laravel.com/go/docs/workflows)）: DB の読み書きはすべて step の中・step には別々の名前・時刻は step の中で取る。

テスト: `workflowtest.Start` → `AssertSleeping` → `client.Travel(10 * time.Minute)` → `Advance` → 締まって次のシーズンが進行中になる・サムネイルの job が積まれる（`queuetest`）。job は `client.Context()` で直接呼び、PNG ができることを確かめる。

## 本番に出すなら（M2 の外）

- Reverb は Laravel Cloud のマネージドに、サムネイルは S3 互換のディスクに（`storage/` はサーバーごとに消える）。
- `APP_URL` を本番のホストに（本番モードは `APP_URL` 以外のホストに 400 を返す）。

費用: M2 はすべてローカル（Docker）で 0 円。
