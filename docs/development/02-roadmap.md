# 02. 全体図とマイルストーン

このリポジトリの全体の構成図と、マイルストーン（終了条件つき）。マイルストーンの正はこのページ。
状態: ドラフト（M2 で作るものが未確定）

## 全体の構成図

凡例: 実線 = 作った ／ 破線 = 予定。

```mermaid
flowchart LR
  subgraph Learn["学びと土台（M0・作った）"]
    Notes["学習ノート docs/learn/"]
    Gate["停止条件 make check・git フック"]
  end

  subgraph Local["手元の Mac（M1・予定）"]
    Browser["ブラウザ"]
    Vite["Vite<br/>React + TypeScript（Inertia）"]
    App["Go の単一バイナリ<br/>go.laravel.com"]
    Worker["queue worker"]
    DB[("PostgreSQL か SQLite")]
  end

  Browser -->|HTTP :8000| App
  Browser -.->|開発時の資産| Vite
  App --> DB
  App -->|ジョブを積む| Worker
  Worker --> DB

  classDef planned stroke-dasharray: 5 5;
  class Local,Browser,Vite,App,Worker,DB planned;
```

費用: M2 まではローカル完結で 0 円。外に出すときだけ費用が出るので、そのときに決める。

## マイルストーン

| # | 名前 | 中身 | 終了条件 | 依存 |
|---|---|---|---|---|
| **M0** | 学びの土台 | 学習ノート（docs/learn/）・DNA・停止条件 | `make check` 緑・main に入る | — |
| **M1** | 雛形が動く | Laravel CLI を入れ `laravel new --go` で生成・DB を決める | `laravel dev` で http://127.0.0.1:8000 が開く・`/up` が 200・`make check` に Go と画面の検査が入って緑 | M0 |
| **M2** | 最初の 1 機能 | 作るアプリを決め、最初の 1 機能をテストから作る | `tests/feature` の機能テストが緑 | M1・**オーナーの決定** |

## 人が決めること

- **M2 で何を作るか**（未確定）。
- M1 の DB: 公式の既定と推奨は PostgreSQL（テストは DB のコピーを作る）。SQLite ならテストはメモリ上の DB で動き、DB サーバーが要らない。
