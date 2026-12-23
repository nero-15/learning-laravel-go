# 06. 裏の処理 — task・queue・workflow

「応答を待たせたくない仕事」を Laravel Go でどこに置くかと、PHP の Laravel には無い 2 つの道具（task と workflow）。
状態: current（公式 docs v0.2.0 と照合済み）
出典: [tasks](https://laravel.com/go/docs/tasks)（ticks を含む）・[context](https://laravel.com/go/docs/context)・[queues](https://laravel.com/go/docs/queues)・[workflows](https://laravel.com/go/docs/workflows)

## 結論: どれを使うか

PHP は要求ごとにプロセスが終わるので、裏の仕事はほぼ queue しかなかった。**Laravel Go はプロセスが常駐するので、選択肢が増える。**

| やりたいこと | 使うもの | 落ちたら | Laravel（PHP）でいうと |
|---|---|---|---|
| 1 つの要求の中で、複数の問い合わせを**同時に**流して速くする | `task.Run`・`task.Both`・`task.Map` | 要求ごと失敗 | 無い（`Concurrency` 門面が近い） |
| 応答を返した後に、**失っても困らない軽い仕事**をする | `r.Background` | 失われる | `dispatch()->afterResponse()` |
| 確実にやりたい仕事を**別の worker** でやる・やり直す | queue の job | 再試行・failed_jobs | Job |
| **何日もまたぐ手順**（待つ・人の承認を待つ・途中で落ちても続きから） | workflow | 続きから再開 | 無い（job の連鎖と状態の列で自作していたもの） |
| 一定間隔で各プロセスの中で走らせる | tick（`Options.Ticks`） | 次の回で続く | 無い |
| 時刻で決まった仕事 | スケジューラー（`commands/schedule.go`） | — | `schedule` |

**自分で `go` を書いて goroutine を立てない。** 理由は 2 つ: (1) 渡した `r` は応答の後に終わるので、中の問い合わせが失敗する。(2) その goroutine の panic は誰も拾わず、**サーバー全体が落ちる**。`task` と `r.Background` はこの 2 つを面倒見てくれる。

## task — 1 つの要求の中で同時に流す

```go
users, orders, err := task.Both(r,
	func(ctx context.Context) (int, error) { return db.Table("users").Count(ctx) },
	func(ctx context.Context) (int, error) { return db.Table("orders").Count(ctx) },
)
if err != nil {
	return web.Fail(err)
}
```

- 応答の遅さは「全部の合計」でなく「一番遅いもの」になる。
- 各関数には**自分の `ctx` を使う**（`r` ではなく）。1 つが失敗すると、ほかの関数の ctx も取り消され、無駄な問い合わせが止まる。
- 数が決まっていなければ `task.NewGroup(r)` → `g.Go(...)` → `g.Wait()`。同時に流す数を絞るなら `task.Map`、最初に返ったものだけ使うなら `task.First`、時間で打ち切るなら `task.Timeout`。

## r.Background — 応答の後に軽い仕事

```go
r.Background(func(ctx context.Context) error {
	return webhooks.OrderShipped(ctx, order.ID)
})
return web.Back()
```

- 応答はすぐ返る。中の `ctx` は応答の後も生きている（`r` は使わない）。
- 要求の本文やアップロードは、ハンドラが返ったら片付けられる。**要るものは先に読んで、変数で渡す。**
- トランザクションの中で呼べば、確定した後に走る（取り消したら捨てられる）。
- プロセスが落ちれば失われる。失いたくない仕事は queue へ。
- 似たものに `r.AfterResponse`（応答の後に流す、ごく短い片付け。一時ファイルの削除など）。

## queue — 確実にやる仕事

```go
// jobs/process_podcast.go
type ProcessPodcast struct {
	PodcastID int64
}

func (j ProcessPodcast) Handle(ctx context.Context) error {
	podcast, err := model.Find[models.Podcast](ctx, j.PodcastID)
	if err != nil {
		return err // エラーを返すと再試行の対象になる
	}
	return store.ProcessPodcast(ctx, podcast)
}

// 投入（ハンドラで）
_, err := queue.Dispatch(r, jobs.ProcessPodcast{PodcastID: podcast.ID})
```

- job は **`Handle(ctx) error` を持つ struct**。公開フィールドが JSON で保存される（DB の接続や開いたファイルを持たせない）。
- **`jobs.All` に登録する**（`laravel make:job` なら自動）。投入した job の `ctx` には、投入した要求のログの値（テナントなど）が引き継がれる。
- 既定の接続は `database`（`jobs` 表）。ほかに `redis`・`sqs`・Laravel Cloud・`sync`（その場で流す。テストの既定）・`discard`。
- worker は `laravel queue:work`（`laravel dev` が一緒に立てる）。
- 再試行・時間切れ・job のミドルウェア・連鎖（chain）・バッチ・まとめての投入・**debounce**（同じ job を短い間に何度も積まない）がある。
- メール・通知は `Send` の代わりに `Queue` を呼べば queue から送られる。

## workflow — 何日もまたぐ手順を 1 つのメソッドで

PHP 版で「3 日後にもう一度メール」をやるには、遅延 job を連ね、進み具合を状態の列に持ち、取りこぼしを掃除するバッチを書いていた。workflow はそれを**ふつうの関数 1 本**で書かせてくれる。

```go
type OnboardUser struct {
	UserID int64 `json:"user_id"`
}

func (o OnboardUser) Handle(run *workflow.Run) error {
	if err := run.Do("send welcome email", o.sendWelcomeEmail); err != nil {
		return err
	}
	if err := run.Sleep(3 * 24 * time.Hour); err != nil { // 3 日寝る（worker は占有しない）
		return err
	}
	projects, err := run.Step("count projects", o.countProjects)
	if err != nil || projects > 0 {
		return err
	}
	return run.Do("send tips", o.sendTips)
}

// 開始（ハンドラで）
_, err := workflow.Start(r, workflows.OnboardUser{UserID: user.ID})
```

### 仕組み（ここが肝）

1. 1 回の「前進」は queue の job 1 本。worker が **`Handle` を毎回頭から**流す。
2. もう済んだ step は、**保存した結果を返すだけ**で中身は流さない。まだの step に来たら流して、結果を保存する。
3. `Sleep`・`WaitFor`（外からの合図を待つ）・再試行の待ちに来たら、そこで止まり、次の前進を必要な時刻に積む。**寝ている間は何も資源を使わない。**

だから、デプロイ・worker の再起動・何日もの待ちをまたいでも、続きから進む。新しい道具は要らず、今の queue の上で動く（遅延できる接続 `database`・`redis`・`sqs` が要る）。`workflows.All` に登録し、`workflow.CreateTables` の表を migration で作る。

### Handle の規則（破ると Laravel が名前つきのエラーで止める）

- **I/O（DB・HTTP）は必ず step の中で。** step の外の問い合わせは、前進ごとに違う値を返しうる。
- 分岐してよいのは、workflow のフィールドと、step・sleep・wait が返した値だけ。時刻や乱数も step の中で取る。
- step・sleep には**それぞれ別の名前**を付ける。
- 中の goroutine は `run.Go` で。`defer` は前進ごとに流れるので、1 回だけやりたいこと（メール送信など）を `defer` に書かない。

### 人を待つ

```go
token := workflow.Token[Decision](fmt.Sprintf("expenses.%d.decision", a.ExpenseID))
decision, err := run.WaitFor(token)   // 別の所が workflow.Resume で値を渡すまで止まる
```

承認の画面のハンドラが `workflow.Resume` を呼べば、続きが流れる。

```go
resumed, err := workflow.Resume(r, token, workflows.Approved)
if err != nil {
	return web.Fail(err)
}
if resumed == workflow.ResumeNotFound { // その token を待つ未完了の run が無い（もう決まった・二度押し）
	return web.Abort(http.StatusNotFound)
}
```

- 戻り値は `ResumeDelivered`（届いた）か `ResumeNotFound`（何も保存しない）。トランザクションの中では確定を待つ `ResumeOnCommit`。
- 1 つの token を持てる未完了の run は 1 本だけ。token にはレコードの ID を入れる（`workflow.Token[T]` を返す関数を 1 つ作り、workflow とハンドラの両方から呼ぶと、値の型もコンパイラが確かめる）。

### 時間つきで待つ — `run.WaitWithin`

```go
decision, decided, err := run.WaitWithin(token, 3*24*time.Hour)
if err != nil {
	return err
}
if !decided { // 時間切れ
	return run.Do("escalate", a.escalate)
}
```

「誰も押さなければ既定のまま進む」の最小形。テストでは `client.Travel` で時間を越えてから前進させる。

### 待つ前に届いた値 — `workflow.ClaimToken`

run が待ちに着く前に `Resume` が来ると、まだ誰も token を持っていないので `ResumeNotFound` になる。開始のときに token を確保しておけば、届いた値は着いた順に取っておかれる。

```go
id, err := workflow.ClaimToken(workflows.ChargedFor(order.ID)).
	Start(r, workflows.ChargeOrder{OrderID: order.ID})
```

### 何度も受け取る — `run.Inbox`

`WaitFor` は 1 回きり。投票・返信・子の処理の結果のように**値が何度も来る**ときは、token の受け箱を開く。`Next` は次の値が来るまで止まり、着いた順に返す（`NextWithin` は時間つき）。

```go
votes := run.Inbox(VotesFor(a.ExpenseID))
for len(approvers) < 2 {
	vote, ok, err := votes.NextWithin(5 * 24 * time.Hour)
	// ...
}
```

送る側はふつうの `workflow.Resume`。時間切れになった読み取りは記録されるので、後の前進でも同じ所で抜ける（遅れて届いた値は失われず、次の `Next` で返る）。

### 同じ物の run を 2 本立てない — `workflow.StartOnce`

```go
started, err := workflow.StartOnce(r, key, workflows.ApproveExpense{ExpenseID: expenseID})
```

鍵を持つ未完了の run があれば何も保存せず、その run を返す（`started.Outcome` が `StartedNew` か `StartedExisting`）。run が終われば鍵は放される。フォームの二度押しや webhook の二重配送への備え。Laravel（PHP）の `ShouldBeUnique` の workflow 版。

### 動いている run があるときの変更

| 変更 | 動いている run への影響 |
|---|---|
| step を足す / 消す | 安全 |
| step の名前を変える | 新しい名前で**もう一度流れる**（副作用のある step は改名しない） |
| 流れを書き直す | 新しい workflow の型を作り、古い run が終わるまで古い型を残す |

## tick — 各プロセスの中で一定間隔に

PHP は要求ごとにプロセスが終わるので、メモリに貯めてまとめて書く、ができなかった。Laravel Go はプロセスが常駐するのでできる。

```go
// bootstrap/app.go の Options
Ticks: []laravel.Tick{
	{
		Name:          "flush-view-counts",
		Every:         10 * time.Second,
		When:          func(host laravel.Host) bool { return host.IsServer() },
		Run:           flushViewCounts,
		RunOnShutdown: true, // 止まるとき、処理中の要求・job が終わった後にもう 1 回流す
	},
},
```

- 走るのは `serve`・各 queue worker・`WithTicks() bool` を持つ常駐コマンド。テストやスケジューラーでは勝手には走らない（テストは `client.Tick("名前")`）。
- **全プロセスがそれぞれ流す。** 全体で 1 回だけ・決まった時刻にやる仕事はスケジューラーへ。
- 間隔は前の回が終わってから数えるので重ならない。`Jitter` で揃って走るのを散らせる。
- 落ちれば最後の間隔ぶんは失われる。**失ってよい値だけ**をこの形にする（閲覧数など）。

## 次に読む

[07-testing.md](07-testing.md) — テストの書き方。
