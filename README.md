# Matchday — Laravel Go で作る、勝手に進む大会の速報盤

架空の 8 チームが 7 試合を戦い、数分で優勝が決まる。進めるのは人ではなく **durable workflow**（途中で落ちても続きから動く処理）で、得点は開いている全員の画面にその場で届く。[Laravel Go](https://laravel.com/go) v0.5.0 を学ぶための締めの成果物。

![速報の画面](docs/images/dashboard.png)

## 動かす

前提は **Docker だけ**（Go・Node・PostgreSQL は手元に要らない）。鍵も費用も要らない。

```bash
make up      # 全部を立てる
open http://localhost:8000
make down    # 止める（DB のデータは volume に残る。消すなら make down-volumes）
```

「大会を始める」を押すか、5 分ごとの自動開催を待つ。

## 見どころ

| 画面 | 見る所 |
|---|---|
| 速報 `/` | 4 試合が同時に進む。別の窓を並べると、同じ得点が同時に変わる。準決勝までは優勝予想ができる |
| 試合 `/matches/{id}` | 際どいゴールは**ビデオ判定**になり、12 秒だけ人の判断を待つ。「取り消す」と得点が減る |
| 舞台裏 `/runs` | 試合の裏の workflow。1 試合のうち worker が働くのは一瞬で、残りは寝ている |
| 大会 `/tournaments` | 過去の大会。同じシードなら組み合わせも得点も同じになる |

![ビデオ判定](docs/images/review.png)

![舞台裏](docs/images/runs.png)

## 壊して証明する

```bash
make chaos SEED=42   # 大会の途中で worker を 3 回強制終了し、記録をシードから照合する
```

試合の中身はシードだけで決まるので、「強制終了した大会」に欠け・重なり・食い違いが無いことを 1 件ずつ機械で確かめられる。

## 使っている Laravel Go の機能

| 機能 | Laravel（PHP）だと | ここでは |
|---|---|---|
| Workflow（step・sleep・時間つきの待ち・Inbox・取り消し） | 無い。遅延 job と状態の列で自作 | [workflows/](workflows) — 試合と大会の進行・ビデオ判定 |
| Broadcasting・Reverb | 同じ | [events/](events) — 得点の生中継 |
| Inertia の生中継 props・後から読む props | `Inertia::defer` など | [handlers/tournaments](handlers/tournaments)・[handlers/matches](handlers/matches) |
| Task（1 つの要求の中の並行処理） | `Concurrency` 門面が近い | [handlers/runs](handlers/runs) |
| Tick（プロセスの中の定期処理） | 無い（毎回プロセスが終わるため） | [services/view_counts.go](services/view_counts.go) — 閲覧数をためて 10 秒ごとに書く |
| AI SDK・自作の書き手 | Laravel AI SDK | [agents/](agents)・[support/newsroom](support/newsroom) — 試合後の戦評 |
| イベント・queue で動く listener・重複しない job | `ShouldQueue`・`ShouldBeUnique` | [listeners/](listeners) |
| 機能フラグ | Pennant | [features/](features) — ビデオ判定の入り切り |
| 多言語（日本語・英語） | `lang/*.json` | [lang/ja.json](lang/ja.json) — 画面とサーバーで 1 枚 |
| モデル・関連・ページ送り・トランザクション・行ロック | Eloquent | [models/](models)・[actions/](actions) |
| 検証・連打の制限・セッション・flash | FormRequest・`throttle` | [handlers/](handlers)・[routes/web.go](routes/web.go) |
| Cache | `Cache::remember` | [actions/scorers.go](actions/scorers.go) — 得点ランキング |
| 独自コマンド・スケジューラー | Artisan・`schedule` | [commands/](commands) |
| CSV を流しながら返す・JSON の API | `streamDownload`・API routes | [handlers/tournamentexports](handlers/tournamentexports)・[handlers/scoreboard](handlers/scoreboard) |
| 時間を早送りするテスト・各種の偽物 | `travel()`・`Queue::fake()` | [tests/feature](tests/feature) — 大会を丸ごと早送りで完走させる |

## AI に戦評を書かせる（任意）

既定の戦評は定型文で、AI は使わない（画面にもそう出る）。替えるときは `.env` に書いて `make up`。

```ini
AI_PROVIDER=anthropic
ANTHROPIC_API_KEY=...
```

1 試合に 1 回、いちばん安いモデルを呼ぶ。自動開催を付けたままだと呼び続けるので、`AUTO_TOURNAMENT=false` も入れておく。

## コードを書く

`make dev` と `make check` は手元に Go 1.27.4 以上・Node.js 22.18 以上・[Laravel CLI](https://laravel.com/go/docs/installation) が要る。

```bash
make setup   # git のフック（整形・秘密・コミットの書式）を有効にする（クローンしたら 1 回）
make dev     # DB と Reverb だけ Docker で立て、手元で動かす（ホットリロード・http://127.0.0.1:8000）
make check   # 停止条件（docs・整形・vet・テスト・型）
make help    # すべてのターゲット
```

`make dev` は `.env` の `BROADCAST_CONNECTION` と `REVERB_*` を使う。前からある `.env` には [.env.example](.env.example) の値を写す。

## ドキュメント

入口は [docs/README.md](docs/README.md) だけ。つまずいた所は [08. 作って分かったこと](docs/learn/08-lessons-from-matchday.md)、全体図は [02. 全体図とマイルストーン](docs/development/02-roadmap.md)。エージェント向けは [AGENTS.md](AGENTS.md) / [CLAUDE.md](CLAUDE.md)。
