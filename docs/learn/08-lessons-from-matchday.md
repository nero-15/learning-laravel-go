# 08. 作って分かったこと — Matchday で踏んだ所

Matchday（M3）を v0.5.0 で作る間に、思い込みが外れた所と、その直し方。
状態: current（v0.5.0 の実物とテストで確かめた）
出典: 同梱の docs の `workflows.md`・`broadcasting.md`・`inertia.md`・`upgrade.md`

## workflow

- **待ちが時間切れになっても、合言葉（token）は run が終わるまで持ち主が変わらない。** `run.WaitWithin` が時間切れになった後の `workflow.Resume` は `ResumeDelivered` を返し、値は黙って捨てられる。「間に合ったか」を `Resume` の戻り値で判断してはいけない。
  → 判定そのものは DB の行に「開いている間・最初の 1 票だけ」書き、`Resume` は workflow を起こす合図にだけ使う（[actions/matches.go](../../actions/matches.go) の `DecideReview`）。
- **`run.Inbox` は、最初に読むまで値を受け取らない。** 早すぎる `Resume` は `ResumeNotFound` で捨てられる。送る側の step を失敗させ、`workflow.Tries` でやり直す。
- **`workflow.CurrentStep(ctx)` は step の外で呼ぶと panic する。** 業務の処理（`actions/`）に書くと、単独では試せなくなる。二重の記録は一意の索引 `(match_id, seq)` で防げば足りる。
- **片方だけ落ちると、もう片方が待ち続ける。** 試合の run が失敗したら大会を、大会が止まったら試合を止める。`workflow.RunFailed`・`workflow.RunCancelled` を聞けば書ける（[listeners/abandon_run.go](../../listeners/abandon_run.go)）。

## 生中継

- **queue で配ると順番が入れ替わりうる**（worker が並行に動くので）。得点のように順番が大事なものは `BroadcastNow` にする。`db.Transaction` の中で発行すれば、コミットの後に配られ、Reverb が落ちていても記録されるだけで試合は止まらない。
- **つながる前の速報は届かない。** 接続したときに 1 回だけ読み直す（[use-reconnect.ts](../../resources/js/hooks/use-reconnect.ts)）。
- `BroadcastProps` を返すイベントは、画面の props をその場で書き換える。見ている人が増えてもサーバーへの読み直しが増えない。

## 画面

- `<Deferred fallback={null}>` は「fallback が無い」とみなされ、画面ごと落ちる。型の検査もサーバーのテストも通るので、**実物のブラウザで開くまで気づけない**。

## v0.2.0 から v0.5.0 へ

| 変わった所 | v0.2.0 | v0.5.0 |
|---|---|---|
| ログインする人のモデル | 印だけ | `AuthIdentifier`・`AuthPassword`・`AuthRememberToken` を書く |
| モデル | 構造体だけ | `model.Model` を埋め込む |
| 応答の後の片付け | `r.OnFinish` | `r.AfterResponse` |
| CSRF の不一致 | 419 | 403 |

全部の一覧は同梱の `docs/upgrade.md`。

## Go の版

- **Go 1.27.0 には、DB の読み取りがまれに永久に止まる不具合がある**（`database/sql` の内部ロック。[golang/go#81043](https://github.com/golang/go/issues/81043)）。テストが数十回に 1 回、何も言わずに止まって見つかった。1.27.4 では直っているので、`go.mod` の `go` の行を Docker と同じ 1.27.4 にして、古い版では動かせないようにした。
- 止まるテストは `-timeout 15s` を付けて繰り返すと、止まった場所が全部書き出される。
