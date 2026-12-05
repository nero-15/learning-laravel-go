# 02. 全体図とマイルストーン

このリポジトリの全体の構成図と、マイルストーン（終了条件つき）。マイルストーンの正はこのページ。
状態: current（M2 は設計まで・保留。M3 は設計を確定し、実装を M3-1 から進める）

## 全体の構成図

凡例: 実線 = `make up` の経路 ／ 破線 = `make dev`（コードを書くとき）の経路 ／ 点線の枠 = 計画中（M3-4 で足す）。

```mermaid
flowchart LR
  subgraph Learn["学びと土台（M0）"]
    Notes["学習ノート docs/learn/"]
    Gate["停止条件 make check・git フック"]
  end

  subgraph Docker["Docker（make up・本番と同じイメージ）"]
    Migrate["migrate --force<br/>（一度流して終わる）"]
    App["app<br/>Go の単一バイナリ :8000"]
    Queue["queue worker"]
    Sched["scheduler"]
    DB[("PostgreSQL 17<br/>volume に保存")]
    Reverb["reverb（計画中・M3-4）<br/>WebSocket で速報を配る"]
  end

  Browser["ブラウザ"] -->|"http://localhost:8080"| App
  Migrate --> DB
  App --> DB
  App -->|ジョブを積む| Queue
  Queue --> DB
  Sched -->|ジョブを積む| Queue
  Queue -.->|"速報（計画中）"| Reverb
  Reverb -.->|"WebSocket（計画中）"| Browser
  style Reverb stroke-dasharray: 5 5

  subgraph Host["手元（make dev・ホットリロード）"]
    Dev["laravel dev<br/>サーバー・worker・Vite :8000"]
  end
  Dev -.->|"127.0.0.1:5432"| DB
```

費用: M3 まではローカル完結で 0 円。使わないときは `make down` で止める。外に出すときだけ費用が出るので、そのときに決める。

## マイルストーン

| # | 名前 | 中身 | 終了条件 | 依存 |
|---|---|---|---|---|
| **M0** ✅ | 学びの土台 | 学習ノート（docs/learn/）・DNA・停止条件 | `make check` 緑・main に入る | — |
| **M1** ✅ | 雛形が動く | `laravel new --go` で生成・PostgreSQL とアプリを Docker で（[ADR-0002](../adr/0002-docker-for-local-and-production.md)） | `make up` で http://localhost:8080 が開く・`/up` が 200・`make check` に Go と画面の検査が入って緑 | M0 |
| **M2** 📐 | 3D ボクセルの世界 | **設計まで完了・実装は保留**。設計は [03-m2-voxel-world.md](03-m2-voxel-world.md)（M2-1〜M2-4） | M2-1〜M2-4 のテストがすべて緑 | M1 |
| **M3** 🚧 | Matchday（締めの成果物） | workflow が進行する架空トーナメントの速報盤（[ADR-0003](../adr/0003-matchday-as-the-capstone.md)）。設計と M3-1〜M3-6 の詳細は [04-m3-matchday.md](04-m3-matchday.md) | `make chaos SEED=42` を 3 回流して 3 回とも `matchday:verify` が緑・CI 緑・`make verify` 緑 | M1 |

## 人が決めること

- M2 の実装を始めるか（M3 の後。取り下げるなら ADR を立てる）。
- 本番をどこに置くか（Laravel Cloud か、コンテナを置ける先か）。
