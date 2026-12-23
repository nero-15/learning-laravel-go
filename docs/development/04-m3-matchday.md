# 04. M3 の設計 — Matchday（workflow が進行する架空トーナメントの速報盤）

M3（締めの成果物）で作るアプリの設計（何を作るか・全体図・データ・画面・マイルストーンごとの詳しい設計 M3-1〜M3-6）。
状態: 確定（2026-12-05 オーナー承認・2026-12-23 に v0.5.0 で実装済み。実装で変えた所は下の表が正で、それより下は承認した時点の設計のまま残す）

ねらい: Laravel Go（v0.2.0）で**しか**自然に書けない所を 1 つのアプリに集め、読んだ人が持ち帰れる見本にする。

## 実装で変えた所（2026-12-23）

| 設計 | 実装 | 理由 |
|---|---|---|
| v0.2.0 | v0.5.0（[ADR-0005](../adr/0005-laravel-go-v0-5-and-newsroom.md)） | オーナーの依頼（最新にする） |
| `match_events.step_key` | 作らない | 二重の記録は一意の索引 `(match_id, seq)` だけで防げる |
| 判定を token の値で受け取る | `matches.review_decision` に先着 1 票を書き、token は起こす合図だけ | 時間切れの後も token は受け取られ、値が捨てられる（[08](../learn/08-lessons-from-matchday.md)） |
| 速報は queue で配る | 得点は `BroadcastNow`、読み直しの合図だけ queue | 並行の worker では順番が入れ替わりうる |
| 判定の待ちは 10 秒 | 12 秒 | 開いてから読んで押すまでの余裕 |
| `matchday:play` | 作らず `matchday:start --seed` | 1 試合だけを動かす使い道が無かった |
| k6 で測る（`make bench`） | 作らない | 測って決めることが今は無い。要るときに足す |
| CI に gitleaks | 入れず、秘密の検査は git のフックだけ | 同じ検査を 2 か所に置かない |
| — | 優勝予想・AI の戦評・日英の切り替え・機能フラグ・CSV・`/api/scoreboard` を足した | ADR-0005 |

残した弱点: 大会の記録は消す仕組みが無く、自動の開催を付けっぱなしにすると増え続ける（1 大会でおよそ 150 行）。シードは画面に出るので、コードを読めば優勝チームを先に計算できる。

## 何を作るか

**Matchday** — 架空のサッカー大会（8 チーム・勝ち抜き・7 試合）が**勝手に進行し**、開いている全員の画面にその場で速報が出る盤。

- 1 試合は **1 本の durable workflow**。キックオフ → 5 分ぶん進める → 寝る → … → 試合終了、を**ふつうの関数 1 本**で書く。worker を殺しても続きから進む。
- 大会も 1 本の workflow。試合の結果を **Inbox** で待ち、勝者を次の回戦に送る。
- 際どいゴールは **VAR**。workflow が人の判断を 10 秒だけ待ち、誰も押さなければゴールのまま進む（人の承認を待つ手順の最小形）。
- 試合の中身は**種（seed）から決まる純粋な関数**。同じ種なら何度やっても同じスコアになる。だから「途中で worker を殺した大会」と「殺さなかった大会」が**一致することを機械で確かめられる**（M3-6）。
- ログインは無い。個人の情報を 1 つも持たない。

大会 1 回は約 5 分（1 試合 90 秒）。`make up` して眺めるだけで全部の機能が動く。

## なぜこれか — Laravel が Go になったから書ける所

「API と画面だけ」にしないために、作る物を機能から逆算した。右端が PHP 版との差。

| 見せ場 | Laravel Go の道具 | 置き場 | PHP の Laravel だと |
|---|---|---|---|
| 試合の進行を 1 本の関数で | `run.Step`・`run.Sleep`・`workflow.Named` | `workflows/play_match.go` | 遅延 job の連鎖 + 状態の列 + 掃除のバッチを自作 |
| 大会が試合の結果を待つ | `run.Inbox`・`workflow.Resume`・`workflow.StartOnce` | `workflows/run_tournament.go` | 無い |
| 人の判断を時間つきで待つ | `run.WaitWithin`・`workflow.Token[T]` | `handlers/reviews` | 無い |
| 途中で落ちても二重に記録しない | `workflow.CurrentStep(ctx).Key` + 一意の索引 | `models/match_event.go` | 自作 |
| 3 回戦ぶんの大会を数十ミリ秒でテスト | `workflowtest.Start`・`client.Travel`・`run.Advance` | `tests/feature/` | 無い |
| ダッシュボードの 4 つの問い合わせを同時に | `task.Run`・`task.Map` | `actions/dashboard.go` | `Concurrency` 門面（別プロセス） |
| 重い props は後から読み、イベントが来たら直す | `inertia.Defer`・`.Live(...)`・`BroadcastProps` | `handlers/dashboard` | —（比べていない） |
| プロセスの中で数えて、まとめて書く | `Options.Ticks`（`RunOnShutdown`） | `services/view_counts.go` | 常駐しないので不可 |
| 1 つの 36MB のイメージが app / worker / scheduler / reverb になる | 単一バイナリ | `compose.yaml` | 典型的には PHP-FPM + nginx + supervisor |

使い所が無い道具は足さない（例: 閲覧数の加算はメモリへの 1 行なので `r.Background` は使わない）。「なぜ使わなかったか」も設計の一部として docs に書く。

## 全体図

```mermaid
flowchart LR
  subgraph Browser["ブラウザ（Inertia + React + UI SDK）"]
    Pages["Dashboard / Tournament / Match / Runs"]
    Echo["Echo（速報の帯・ライブ props）"]
  end

  subgraph Docker["Docker（make up・同じイメージ 1 つ）"]
    App["app :8000<br/>ルート・検証・task で並行に読む<br/>tick: 閲覧数をまとめて書く"]
    Queue["queue worker<br/>workflow の前進・配送"]
    Sched["scheduler<br/>大会を StartOnce"]
    Reverb["reverb :8080（手元専用）"]
    DB[("PostgreSQL 17")]
  end

  Pages -->|"GET（props）"| App
  Pages -->|"POST /tournaments・POST …/reviews"| App
  App --> DB
  App -->|"workflow.Start / Resume"| Queue
  Sched -->|"StartOnce(tournament)"| Queue
  Queue -->|"RunTournament ⇄ PlayMatch（Inbox）"| DB
  Queue -->|"MatchEventRecorded を配る"| Reverb
  Reverb -->|WebSocket| Echo
  Echo --> Pages
```

## workflow の形（設計の芯）

```go
// workflows/play_match.go（形だけ。API は公式 docs の workflows で確かめた名前）
func (p PlayMatch) Handle(run *workflow.Run) (Result, error) {
	match, err := run.Step("kick off", p.kickOff)
	if err != nil {
		return Result{}, err
	}
	for seg := range sim.Segments { // 18 区間 = 試合の 5 分ずつ
		if err := run.Sleep(match.SegmentLength, workflow.Named(fmt.Sprintf("segment %d", seg))); err != nil {
			return Result{}, err
		}
		played, err := run.Step(fmt.Sprintf("play segment %d", seg), p.play(seg))
		if err != nil {
			return Result{}, err
		}
		for _, review := range played.Reviews { // 際どいゴールだけ
			decision, decided, err := run.WaitWithin(ReviewOf(p.MatchID, review.Seq), match.ReviewWindow)
			if err != nil {
				return Result{}, err
			}
			if decided && decision == Overturn {
				if err := run.Do(fmt.Sprintf("overturn %d", review.Seq), p.overturn(review.Seq)); err != nil {
					return Result{}, err
				}
			}
		}
	}
	return run.Step("full time", p.fullTime) // 同点なら PK 戦もここで決め、大会の Inbox に結果を送る
}
```

- **step を粗くする理由**: `Handle` は前進のたびに頭から流れ、済んだ step は保存した結果を返すだけ。1 分 = 1 step（90 個）にすると読み直しが増えるので、5 分 = 1 step（18 個）にする。
- **1 試合 = 1 run にする理由**: `run.Go` の並行は「寝る前に全部待つ」決まりがある。試合は寝ながら進むので、同時に進む試合は別の run にして、大会の run が Inbox で待つ。

## データ

| 表 | 主な列 | 決まり |
|---|---|---|
| `tournaments` | `name`・`seed`・`status`・`champion_team_id`・`run_id`・`started_at`・`finished_at` | 進行中は 1 つだけ（`workflow.StartOnce` の鍵 1 か所で守る） |
| `teams` | `tournament_id`・`name`・`short`・`color`（0〜15）・`strength` | `Unique(tournament_id, name)`。名前はすべて架空 |
| `matches` | `tournament_id`・`round`・`slot`・`home_team_id`・`away_team_id`・`home_score`・`away_score`・`status`・`winner_team_id`・`run_id`・`kickoff_at` | `Unique(tournament_id, round, slot)` |
| `match_events` | `match_id`・`seq`・`minute`・`kind`・`team_id`・`player`・`step_key` | **`Unique(match_id, seq)`** — step がやり直されても二重に入らない |
| `view_counts` | `match_id`・`views` | tick が加算で UPSERT |

## 画面（UI は shadcn の go-react kit）

| ページ | 中身 | kit の部品 |
|---|---|---|
| 外枠 | サイドバー・パンくず・接続の状態（`useConnectionStatus`）・明暗の切り替え | sidebar・breadcrumb・badge・toggle・sheet |
| `/` Dashboard | 進行中の試合・勝ち上がり表・得点ランキング（後から読む）・速報の帯 | card・badge・avatar・skeleton・sonner |
| `/tournaments/{tournament}` | 勝ち上がり表（イベントで更新） | card・tooltip |
| `/matches/{match}` | スコア・経過・VAR の判定（残り秒つき） | dialog・button・spinner・alert |
| `/runs` 舞台裏 | workflow の run と step の一覧（何回目の試行か・寝ているか・何を待っているか） | collapsible・badge |
| 大会を始める | 種・速さを入れて開始 | dialog・input・label・select |

## 公開しても安全にする決まり

| 心配 | 決まり |
|---|---|
| 秘密の混入 | `.env` は追跡しない（確認済み）。Reverb の鍵は手元用のダミーだけを `.env.example` に。gitleaks を pre-commit だけでなく **CI でも**流す（M3-6） |
| 実在の名前・商標 | チーム・選手はすべて生成した架空の名前。実在のクラブ・大会・選手・エンブレムを使わない |
| 個人の情報 | ログイン無し。IP は連打の制限がメモリで数えるだけで、保存しない |
| 書き込み口の悪用 | 書き込みは 2 つだけ（大会の開始・VAR の判定）。どちらも検証 + `ThrottlePer`。大会は同時に 1 つなので、workflow を無限に積めない |
| 公開チャンネルの中身 | 配るのは画面に出す値だけ（内部の列は `json:"-"`） |
| β 版への依存 | `go.laravel.com` v0.2.0・`@ui-sdk/*` 0.1.0-beta を版まで固定。上げるときは 1 PR |
| 数字の誇張 | README の数字は自分で測ったものだけ。測り方と機械を併記する |

費用: すべてローカル（Docker）で 0 円。

## 進め方（1 マイルストーン = 1 PR・上から順）

| # | 名前 | 中身 | 終了条件 | 依存 |
|---|---|---|---|---|
| **M3-0** | 設計を docs に | この文書・[ADR-0003](../adr/0003-matchday-as-the-capstone.md)・[02-roadmap.md](02-roadmap.md)・[06-async.md](../learn/06-async.md) の追記 | `make check` 緑 | — |
| **M3-1** | 外枠 | UI SDK の go-react kit・アプリの外枠・空の Dashboard | `/` が Dashboard・`make verify` 緑 | M3-0 |
| **M3-2** | データと sim | 表・モデル・決定的な sim・task で並行に読むページ | 同じ種で同じ結果・各ページの props のテスト | M3-1 |
| **M3-3** | 1 試合 = 1 workflow | `PlayMatch`・冪等な記録・時間を進めるテスト | 1 試合が最後まで進み sim と一致 | M3-2 |
| **M3-4** | 生中継 | Reverb・ライブ props・速報の帯 | `AssertBroadcasted`・ブラウザ 2 つで即座に出る | M3-3 |
| **M3-5** | 大会と VAR | `RunTournament`（Inbox）・VAR（`WaitWithin`） | 大会が最後まで回る・VAR の覆し / 時間切れ | M3-4 |
| **M3-6** | 壊して証明する | chaos・verify・tick・計測・CI・README | `make chaos` 3 回とも verify 緑・CI 緑 | M3-5 |

1 マイルストーン = 1 PR。issue は立てず、この文書を正にする（2026-12-05 オーナーの判断）。

## M2（3D ボクセルの世界）との関係

M2 は設計のまま保留。Reverb・ポートの移動・`VITE_REVERB_*` の焼き込みなど、M2 で確かめた決まりは M3-4 でそのまま使う。M2 は**保留のまま残す**（2026-12-05 の既定。取り下げるなら [03-m2-voxel-world.md](03-m2-voxel-world.md) の状態を変え、`vgpu` と Welcome の地形も消せる）。

## 出典

- 公式 docs: [workflows](https://laravel.com/go/docs/workflows)・[tasks](https://laravel.com/go/docs/tasks)・[broadcasting](https://laravel.com/go/docs/broadcasting)・[inertia](https://laravel.com/go/docs/inertia)・[testing](https://laravel.com/go/docs/testing)（2026-12-05 の Web 版。実装のときは go.mod の版に同梱の docs で確かめ直す）
- UI: [shadcn/laravel-starter-kits](https://github.com/shadcn/laravel-starter-kits) の `go-react`

## マイルストーンごとの詳しい設計

各節の「確かめること」は、その実装の PR の最初に同梱の docs で照合し、結果をこの文書に書き戻す。

### M3-1 外枠（UI SDK の go-react kit）

依存: M3-0

#### 目的

UI の部品を [shadcn/laravel-starter-kits](https://github.com/shadcn/laravel-starter-kits) の `go-react`（UI SDK）にし、全ページが乗る外枠を作る。中身はまだ空でよい。

#### kit について確かめたこと（2026-12-05・リポジトリの `registry.json` と `go-react/` を読んだ）

- 入れ方は `npx shadcn add shadcn/laravel-starter-kits/go-react`。
- 入るのは **部品 26 個**（`resources/js/components/ui/`）・`hooks/use-flash-toast.ts`・`hooks/use-mobile.tsx`・`lib/utils.ts`・`components.json`、そして **`resources/css/app.css` の上書き**（テーマの変数）。ページやレイアウトは入らない。
- 足される依存: `@ui-sdk/core`・`@ui-sdk/react`（どちらも `^0.1.0-beta.24`）・`class-variance-authority`・`cn`・`lucide-react`・`tw-animate-css`。kit の `package.json` は devDependencies に `shadcn` も持つ。
- `tsconfig.json`（`@/*` の別名）と `vite.config.ts` は、このリポジトリの今の内容と kit の内容が同じ。変更は要らない。
- 部品: alert・avatar・badge・breadcrumb・button・card・checkbox・collapsible・dialog・dropdown-menu・icon・input・label・navigation-menu・placeholder-pattern・select・separator・sheet・sidebar・skeleton・sonner・spinner・toggle・toggle-group・tooltip。**table・tabs・progress は無い。**

#### やること

| 置き場 | 中身 |
|---|---|
| `package.json` | kit の依存を足す。β 版は `^` を外して版を固定する（ADR-0002 の決まり） |
| `resources/css/app.css` | kit の内容に差し替える（今の `@theme` のフォントは kit 側にも入っている） |
| `resources/js/components/ui/` | kit の 26 個をそのまま置く（**手を入れない**。上げ直せるように） |
| `resources/js/layouts/app-layout.tsx` | サイドバー（Dashboard・Tournament・Runs）・パンくず・明暗の切り替え・接続の状態を出す場所（中身は M3-4） |
| `resources/js/app.tsx` | 既定のレイアウトを当てる・`useFlashToast` を呼ぶ |
| `resources/js/pages/Dashboard.tsx` | 空の状態（「大会はまだ無い」）だけ |
| `handlers/dashboard/dashboard.go`・`routes/web.go` | `/` を Dashboard に差し替える |
| `docs/adr/0004-*.md` | 「UI の部品は UI SDK の go-react kit を使う」。得るもの: 公式の雛形の fork なので ADR-0001 と矛盾しない。失うもの: β 版への依存 |

#### 確かめること（実装の前に）— 結果（2026-12-05）

- [x] kit に無い部品: `@ui-sdk/react` には `tabs`・`progress`・`meter` があるが **table は無い**。表は素の `<table>` に Tailwind を当てる。
- [x] `vp check` は kit の部品のままで緑（除外は要らない）。
- [x] Welcome の地形: M2 は保留のまま残すので、`vgpu` ごと残し、Welcome は `/welcome` に移す（`/` は Dashboard）。
- [x] kit の `app.css` は `shadcn/tailwind.css` を読むので、`shadcn` を devDependencies に固定の版で入れる。
- [x] サイドバーの項目は、ページができたマイルストーンで足す（今は Dashboard だけ。無いページへのリンクを置かない）。接続の状態の badge は M3-4 で足す。

#### テスト（終了条件）

- `/` が `AssertOK().AssertInertia("Dashboard")`。
- `make check` 緑・`make verify`（本番ビルド）緑・`make up` で外枠が出る（明・暗の両方を目で見る）。

### M3-2 データと決定的なシミュレーション（sim）

依存: M3-1

#### 目的

大会のデータと、試合を決める**純粋な関数**（`sim`）を作り、seed したデータで全ページが読めるようにする。まだ何も動かない（進行は M3-3 から）。

#### やること

| 置き場 | 中身 |
|---|---|
| `database/migrations/` | `tournaments`・`teams`・`matches`・`match_events`・`view_counts`（列と索引は この文書の「データ」）。`laravel make:migration` で作る |
| `models/` | `Tournament`・`Team`・`Match`・`MatchEvent`。関連（大会 → 試合 → 経過）。配らない列は `json:"-"` |
| `sim/sim.go` | **I/O をしない**パッケージ。`Draw(seed) []Team`（架空の名前を生成）・`Segment(seed, matchID, seg, home, away) []Event`・`Shootout(seed, matchID) Side`。乱数は種から作る（標準の `math/rand/v2`）。同じ引数なら必ず同じ結果 |
| `sim/names.go` | 架空の地名・人名の部品の表。**実在のクラブ・選手の名前を入れない** |
| `actions/dashboard.go` | `LoadDashboard(ctx)`: 進行中の試合・勝ち上がり表・直近の経過・閲覧数を **`task.Run` で同時に**読む。各関数は自分の `ctx` を使う |
| `handlers/dashboard`・`handlers/tournaments`・`handlers/matches` | `Show` だけ。得点ランキングは `inertia.Defer`（最初の描画を待たせない） |
| `handlers/runs` | `Index`: 試合の `run_id` を集め、`task.Map(r, ids, 4, ...)` で `workflow.Find` を並行に引く（M3-3 までは空の一覧） |
| `database/seeders/`・`database/factories/` | 「2 回戦の途中」の大会 1 つ（終わった試合・進行中の試合・これからの試合が揃う） |
| `resources/js/pages/` | Dashboard・Tournaments/Show（勝ち上がり表）・Matches/Show（経過）・Runs/Index。型は Go の JSON に合わせて 1 か所（`resources/js/types/`）に |

#### 設計の要点

- **N+1 を作らない**: 一覧は eager load と `WithCount`。テストで問い合わせの数を縛れるなら縛る（手段は testing の docs で確かめる）。
- **task の落とし穴**: トランザクションの中では、並行にした問い合わせも 1 本の接続を順番に使う（公式 docs の tasks）。**テストは各クライアントがトランザクションの中で走る**ので、テストでは速さの差が出ない。速さは M3-6 で本番のイメージに対して測る。
- スコアは `matches` に持つ（経過から毎回数え直さない）。経過と食い違わないことは M3-6 の検査が守る。

#### テスト（終了条件）

- `sim`: 同じ種で 2 回呼ぶと同じ結果・種 42 の決勝のスコアを固定値で持つ・名前の表に重複が無い（Go の単体テスト。DB を使わない）。
- 各ページが `AssertInertia(...)` と主な props（`AssertProp`）・得点ランキングは `AssertDeferred`。
- `make check` 緑。

### M3-3 1 試合 = 1 workflow（PlayMatch）

依存: M3-2

#### 目的

1 試合を **1 本の durable workflow**（`PlayMatch`）で進める。3 日かかる手順でも 90 秒の試合でも同じ書き方になることを、時間を進めるテストで示す。

#### やること

| 置き場 | 中身 |
|---|---|
| `workflows/play_match.go` | 形は この文書の「workflow の形」。ここでは VAR の待ちを**入れない**（M3-5 で足す） |
| `workflows/workflows.go`・`bootstrap/app.go` | `workflows.All` に登録・`Options.Workflows` に配線 |
| `database/migrations/` | `workflow.CreateTables` |
| `actions/matches.go` | `RecordEvents(ctx, matchID, events)`: 経過の挿入とスコアの更新を **1 つのトランザクション**で。`step_key` に `workflow.CurrentStep(ctx).Key` を入れ、`Unique(match_id, seq)` に当たったら「もう入っている」として成功にする（`db.IsUniqueViolation`） |
| `commands/` | `matchday:play {match}`（手で 1 試合始める。`workflow.StartOnce` の鍵は `match:{id}`） |
| `.env.example`・`services/` | `MATCH_SEGMENT_SECONDS=5`（環境変数は `services.New` で読む。ハンドラや workflow で直接読まない） |

#### 設計の要点

- **I/O はすべて step の中**。時刻は step の中で `date.Now(ctx)`。`Handle` の分岐に使ってよいのは、workflow のフィールドと step・sleep が返した値だけ。
- **step と sleep の名前は 1 つずつ別**（`segment 0`・`play segment 0` …）。同じ名前を使うと run が失敗する。
- **冪等**: step は「保存の直前に落ちる」と、もう一度流れる。だから書き込みは一意の索引で二重を弾く。`CurrentStep(ctx).Key` は試行をまたいで同じ値（公式 docs）。
- **流れを変えたいとき**: 進行中の run がある間に step の名前を変えると、その step がもう一度流れる。作り直すなら型を分ける（`PlayMatchV2`）。学びとして docs に 1 行。

#### テスト（終了条件）

```go
// 形だけ。名前は公式 docs の workflows・testing で確かめたもの
run := workflowtest.Start(client, workflows.PlayMatch{MatchID: match.ID})
run.AssertSleeping()
for range sim.Segments {
	client.Travel(5 * time.Second)
	run.Advance()
}
run.AssertCompleted()
```

- 1 試合が最後まで進み、スコアが `sim` の結果と一致する・`AssertStepRan("full time")`。
- **やり直しても二重にならない**: 同じ区間の `RecordEvents` を 2 回呼んでも経過の数が変わらない（action を `client.Context()` で直接呼ぶ）。
- 途中まで進めた run が `AssertSleeping()` で、試合の `status` が `live`。
- 目で見る: `make up` → `matchday:play` → `/runs` に step が 1 つずつ増える。`docker compose restart queue` しても続きから進む。
- `make check` 緑。

### M3-4 全員に生中継する（Reverb・ライブ props・速報の帯）

依存: M3-3

#### 目的

試合の経過を、開いている全員の画面にその場で出す。「イベントの中身で画面を直す」と「イベントを合図に props を取り直す」を**使い分ける**。

#### やること

| 置き場 | 中身 |
|---|---|
| `events/match_event_recorded.go` | `MatchEventRecorded{MatchID, Seq, Minute, Kind, TeamID, Player, HomeScore, AwayScore}`。`BroadcastOn()` は `broadcast.Public("matches")` と `broadcast.Public(fmt.Sprintf("matches.%d", id))` |
| `events/bracket_advanced.go` | `BracketAdvanced{TournamentID}`（M3-5 で発行する。ここでは型と購読だけ） |
| `actions/matches.go` | `RecordEvents` の後に `event.Dispatch`。トランザクションの中で発行すれば、確定の後に配られる（公式 docs の broadcasting） |
| `handlers/matches` | スコアの prop を `.Live(events.MatchEventRecorded{MatchID: id})` に。イベントに `BroadcastProps()` を足し、**追加の要求なし**で画面のスコアを直す |
| `handlers/dashboard`・`handlers/tournaments` | 勝ち上がり表の prop を `.Live(events.BracketAdvanced{...})` に（合図で取り直す。既定で 1 秒に 1 回まで） |
| npm | `@laravel/echo-react`・`laravel-echo`・`pusher-js`。**`@inertiajs/react` を `^3.11.0` 以上に上げる**（ライブ props の要件。今は `^3.8.0`） |
| `resources/js/app.tsx` | `configureEcho({ broadcaster: 'reverb', namespace: false })`・`createInertiaApp` に `live: echo()` |
| `resources/js/components/ticker.tsx` | `useEchoPublic('matches', 'MatchEventRecorded', ...)` で速報の帯。ゴールは `toast`（sonner） |
| `resources/js/layouts/app-layout.tsx` | `useConnectionStatus()` を badge に（connected / reconnecting / failed） |
| `compose.yaml`・`Makefile`・`Dockerfile`・`.env.example` | M2 の設計（`docs/development/03-m2-voxel-world.md` の M2-3）のとおり: `reverb` のサービス・アプリを 8000 番へ・`VITE_REVERB_*` を画面のビルドに渡す・手元用のダミーの鍵 |

#### 使い分け（docs に表で残す）

| 画面の値 | 方式 | 理由 |
|---|---|---|
| 速報の帯・ゴールの通知 | `useEchoPublic` で中身を受ける | 流れて消える値。props に持たない |
| 試合ページのスコア | Live + `BroadcastProps` | 値が小さく、イベントに全部入っている。要求を 1 本も増やさない |
| 勝ち上がり表・ランキング | Live（合図で取り直す） | 集計が要る。イベントに全部は入れられない |

#### 確かめること

- [ ] `BroadcastProps` が返す形と、配列の prop（進行中の試合の一覧）の一部だけを直せるか。直せなければ一覧は「合図で取り直す」にする。
- [ ] `.Live(...)` を付けられる prop の種類（`inertia.Lazy`・`inertia.Defer`）と、公開チャンネルで使うときの書き方（`LiveOn`）。
- [ ] Reverb は手元専用（M2 で確認済み）。本番に出す話は M3 の外。

#### テスト（終了条件）

- `broadcasttest.New(client)` → 1 区間進める → `AssertBroadcasted(func(e events.MatchEventRecorded, b broadcasttest.Broadcast) bool { ... })` でチャンネルと中身を確かめる。
- 配る JSON に内部の列が無い（`step_key` など）。
- 目で見る: ブラウザ 2 つで、片方に出た経過がもう片方にも即座に出る。worker を止めると badge が変わらず経過だけ止まり、戻すと続く。
- `make check` 緑。

### M3-5 大会の進行（Inbox）と VAR（人の判断を待つ）

依存: M3-4

#### 目的

大会を 1 本の workflow（`RunTournament`）で進める。同時に走る試合の結果を **Inbox** で待ち、勝者を次の回戦へ送る。試合には **VAR**（人の判断を時間つきで待つ）を足す。

#### 大会の進行

```go
// workflows/run_tournament.go（形だけ）
func (t RunTournament) Handle(run *workflow.Run) error {
	bracket, err := run.Step("draw bracket", t.draw) // チームと 1 回戦の組み合わせを sim から作る
	if err != nil {
		return err
	}
	results := run.Inbox(ResultsOf(t.TournamentID))
	for round := 1; round <= bracket.Rounds; round++ {
		n, err := run.Step(fmt.Sprintf("kick off round %d", round), t.kickOff(round)) // 各試合の PlayMatch を始める
		if err != nil {
			return err
		}
		for range n {
			result, err := results.Next()
			if err != nil {
				return err
			}
			if err := run.Do(fmt.Sprintf("advance match %d", result.MatchID), t.advance(result)); err != nil {
				return err
			}
		}
	}
	return run.Do("crown champion", t.crown)
}
```

| 置き場 | 中身 |
|---|---|
| `workflows/run_tournament.go` | 上の形。`kickOff` は step の中で各試合を `workflow.StartOnce(ctx, "match:{id}", PlayMatch{...})`（step がやり直されても二重に始まらない） |
| `workflows/play_match.go` | `full time` の step の最後で `workflow.Resume(ctx, ResultsOf(tournamentID), result)` |
| `handlers/tournaments` | `Store`: `r.Validate[NewTournament]()`（種・速さ）→ `workflow.StartOnce(r, "tournament", RunTournament{...})`。`started.Outcome` が `StartedExisting` なら「もう進行中」を 422 で返す。`ThrottlePer(1, time.Minute)` |
| `commands/schedule.go` | 5 分ごとに `StartOnce`（進行中なら何もしない。置いておくだけで盤が動き続ける。`AUTO_TOURNAMENT=false` で切れる） |
| `actions/tournaments.go` | `Advance`: 勝者を次の試合の枠に入れ、`BracketAdvanced` を発行 |

#### VAR — 人の判断を待つ

| 置き場 | 中身 |
|---|---|
| `workflows/play_match.go` | この文書の形のとおり、際どいゴールごとに `run.WaitWithin(ReviewOf(matchID, seq), window)`。`decided == false`（時間切れ）ならゴールのまま |
| `workflows/tokens.go` | `ReviewOf(matchID, seq) workflow.Token[Decision]`・`ResultsOf(tournamentID) workflow.Token[Result]`。鍵の文字列を作る場所を 1 か所に |
| `handlers/reviews/reviews.go` | `Store`（`POST /matches/{match}/reviews/{seq}`）: 検証（`stand` か `overturn`）→ `workflow.Resume(r, ReviewOf(...), decision)`。`ResumeDelivered` なら戻る・`ResumeNotFound`（もう締め切った）なら 422。`ThrottlePer(1, 2*time.Second)` |
| `resources/js/pages/Matches/Show.tsx` | 審議中だけ dialog を出す（残り秒・2 つのボタン・押した後は spinner）。締め切りは経過のイベントで閉じる |

AGENTS.md の決まりどおり、判定は `matches` に独自の動詞を足さず、**副リソースのハンドラ**（`reviews`）にする。

#### 確かめること（同梱の docs で。Web 版に書かれていなかった所）

- [ ] **step の中から `workflow.StartOnce` を呼んでよいか。** docs にあるのはルートからの開始だけ。だめなら、step で `queue.NewBatch(...)` を積む形か、`workflow.RunCompleted` の listener から `Resume` する形にする。
- [ ] **Inbox に、待ち始める前に届いた値が残るか。** 残らないなら大会の run を `workflow.ClaimToken(ResultsOf(id))` つきで始める。
- [ ] 1 つの token に複数回 `Resume` できるのは Inbox だけか（`WaitFor` は 1 回きり）。
- [ ] `WaitWithin` の待ちに名前が要るか（sleep と同じく別々の名前が要るなら `workflow.Named`）。

#### テスト（終了条件）

- **大会が最後まで回る**: `workflowtest.Start(client, RunTournament{...})` → 時間を進めて前進を繰り返す → `AssertCompleted()`・優勝が `sim` の結果と一致・`BracketAdvanced` が配られる。3 回戦ぶんが 1 秒かからずに終わる。
- **VAR を覆す**: `run.AssertWaitingFor(ReviewOf(...))` → `run.Resume(token, Overturn)` → `AssertStepRan("overturn N")`・スコアが 1 減る。
- **VAR の時間切れ**: `client.Travel(window)` → `Advance()` → `AssertStepNotRan("overturn N")`・スコアはそのまま。
- **二重の開始**: 進行中に `POST /tournaments` → 422。1 分以内の 2 回目 → 429。締め切った後の判定 → 422。
- `make check` 緑。

### M3-6 壊して証明する（chaos・verify・tick・計測・CI）

依存: M3-5

#### 目的

「落ちても続きから進む」「速い・軽い」を**主張でなく再現できる手順**にする。これで学習を締める。

#### 1. 壊して証明する

| 置き場 | 中身 |
|---|---|
| `commands/verify.go` | `matchday:verify {tournament}`: 下の不変条件を DB と `sim` から確かめ、破れていたら 1 行ずつ出して終了コード 1 |
| `Makefile` | `make chaos SEED=42`: 種 42 の大会を始め、進行中に `docker compose kill queue` → 数秒待つ → `up -d queue` を乱数の間隔で繰り返し、終わったら `matchday:verify` |

不変条件（規則は `actions` の 1 か所に置き、コマンドとテストの両方から呼ぶ）:

1. 各試合の経過の `seq` が 0 から連番で、欠けも重複も無い。
2. DB のゴールの経過が、同じ種の `sim` の結果と**完全に一致**する（分・チーム・選手）。
3. スコア = ゴールの数 − VAR で取り消した数。
4. 終わった試合の勝者が、次の回戦の枠に入っている。優勝は 1 チームだけ。
5. 大会と全試合の run が完了している（`workflow.Find`）。

#### 2. プロセスの中で数えて、まとめて書く（tick）

| 置き場 | 中身 |
|---|---|
| `services/view_counts.go` | 試合ごとの閲覧数をメモリで数える（`sync` で守る）。`Flush(ctx)` が差分を `views = views + ?` の UPSERT で 1 回書く |
| `handlers/matches` | `Show` で `services.From(r).ViewCounts.Add(id)`（`r.IsPrefetch()` のときは数えない） |
| `bootstrap/app.go` | `Ticks`: `{Name: "flush-view-counts", Every: 10 * time.Second, When: func(h laravel.Host) bool { return h.IsServer() }, Run: flushViewCounts, RunOnShutdown: true}` |

加算で書くので、app を何台にしても合う。落ちたら最大 10 秒ぶんを失う —— **失ってよい値だけ**をこの形にする、と docs に書く。テストは `client.Tick("flush-view-counts")`。

#### 3. 測る

| 測るもの | 測り方 |
|---|---|
| イメージの大きさ・起動から `/up` が 200 になるまで・app のメモリ | `docker image ls`・`docker stats`・`make up` の時間 |
| ダッシュボードの p50 / p95（大会の進行中・同時 50 人） | `grafana/k6` を Docker で、`make up` の app に当てる（`make bench`） |
| `task.Run` の効き | 同じ 4 つの問い合わせを順番に流す計測用の関数を **`_test.go` の中だけ**に置き、Go のベンチで比べる。**トランザクションの外で測る**（中だと接続を順番に使うので差が出ない） |

README には、数字・測った機械・測り方・日付を並べて載せる。PHP 版との比較は**自分で測っていないので書かない**。

#### 4. 公開の守り（CI）

| 置き場 | 中身 |
|---|---|
| `.github/workflows/check.yml` | PR と main で `make check` と gitleaks。pre-commit は gitleaks が無いと黙って飛ばすので、**CI を最後の関門**にする |
| `README.md` | 何が見られるか（GIF 1 枚）・3 コマンドで動かす・「読むならここ」（`workflows/play_match.go` → `workflows/run_tournament.go` → `tests/feature/tournament_test.go` → `actions/dashboard.go`）・架空の名前だという断り・β 版への依存 |
| `docs/development/02-roadmap.md` | M3 を ✅ に。「学んだこと・使わなかった道具とその理由」を 04 の末尾に |

#### 確かめること

- [ ] trace（OpenTelemetry）で、並行にした問い合わせが横に並んで見えるか。`.env.example` に `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` はあるが、Web 版の docs の目次からは該当ページを見つけられなかった。同梱の docs を探し、あれば手元の受け口（Jaeger など）を compose の profile で足して画面を 1 枚 README に。無ければやらない。
- [ ] トランザクションの外でベンチを流す手段（`laraveltest` の option）。無ければ k6 の数字だけにする。
- [ ] CI で Docker の postgres を立てる形（`make check` が自分で立てるので、そのまま通るか）。

#### 終了条件（= 学習の終了）

- `make chaos SEED=42` を 3 回流して 3 回とも `matchday:verify` が緑。
- `client.Tick` のテスト・不変条件のテスト（わざと二重の経過を入れると落ちる）が緑。
- README の数字がすべて `make bench` などで再現できる。
- CI が緑・`make verify` 緑。
