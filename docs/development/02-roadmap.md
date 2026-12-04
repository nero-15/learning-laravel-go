# 02. 全体図とマイルストーン

このリポジトリの全体の構成図と、マイルストーン（終了条件つき）。マイルストーンの正はこのページ。
状態: current（M2 は設計まで。実装は保留）

## 全体の構成図

凡例: 実線 = `make up` の経路 ／ 破線 = `make dev`（コードを書くとき）の経路。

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
  end

  Browser["ブラウザ"] -->|"http://localhost:8080"| App
  Migrate --> DB
  App --> DB
  App -->|ジョブを積む| Queue
  Queue --> DB
  Sched -->|ジョブを積む| Queue

  subgraph Host["手元（make dev・ホットリロード）"]
    Dev["laravel dev<br/>サーバー・worker・Vite :8000"]
  end
  Dev -.->|"127.0.0.1:5432"| DB
```

費用: M2 まではローカル完結で 0 円。使わないときは `make down` で止める。外に出すときだけ費用が出るので、そのときに決める。

## マイルストーン

| # | 名前 | 中身 | 終了条件 | 依存 |
|---|---|---|---|---|
| **M0** ✅ | 学びの土台 | 学習ノート（docs/learn/）・DNA・停止条件 | `make check` 緑・main に入る | — |
| **M1** ✅ | 雛形が動く | `laravel new --go` で生成・PostgreSQL とアプリを Docker で（[ADR-0002](../adr/0002-docker-for-local-and-production.md)） | `make up` で http://localhost:8080 が開く・`/up` が 200・`make check` に Go と画面の検査が入って緑 | M0 |
| **M2** 📐 | 3D ボクセルの世界 | **設計まで完了・実装は保留**。設計は [03-m2-voxel-world.md](03-m2-voxel-world.md)（M2-1〜M2-4） | M2-1〜M2-4 のテストがすべて緑 | M1 |

## 人が決めること

- M2 の実装を始めるか。
- 本番をどこに置くか（Laravel Cloud か、コンテナを置ける先か）。
