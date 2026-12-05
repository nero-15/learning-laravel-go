# ADR-0003: 締めの成果物を Matchday（workflow が進行する速報盤）にする

状態: 採用（2026-12-05）

## 背景

- 学習の締めに、Laravel Go で**しか**自然に書けない所（durable workflow・task・tick・ライブ props・単一バイナリ）を 1 つのアプリに集めたい。
- M2（3D ボクセルの世界、[03-m2-voxel-world.md](../development/03-m2-voxel-world.md)）は設計まで済んでいるが、見せ場が画面側（WebGPU）に寄り、Laravel Go 側のコードが薄い。workflow・Inbox・人の判断を待つ手順のどれも出てこない。

## 決定

1. 締めの成果物は **Matchday**: 架空の 8 チームの勝ち抜き大会が workflow で勝手に進行し、全員の画面に速報が出る盤。設計の正は [04-m3-matchday.md](../development/04-m3-matchday.md)。
2. 1 試合 = 1 workflow（`PlayMatch`）、大会 = 1 workflow（`RunTournament`。試合の結果を Inbox で待つ）、際どいゴールは VAR（`run.WaitWithin` で人の判断を時間つきで待つ）。
3. 試合の中身は種から決まる純粋な関数（`sim`）。だから「worker を殺した大会」と「殺さなかった大会」の一致を機械で確かめられる。
4. M2 は**保留のまま残す**（取り下げない）。Reverb など M2 で確かめた決まりは M3-4 で使う。
5. issue は立てず、マイルストーン（M3-0〜M3-6）ごとに 1 PR。

## 結果

- 得るもの: workflow の芯（step・sleep・wait・Inbox・冪等）を、時間を進めるテストと壊す試験（chaos）の両方で示せる。すべてローカル（Docker）で 0 円。
- 失うもの: 画面の派手さ（3D）は無い。UI SDK と workflow のテスト道具など β 版への依存が増える（版を固定し、上げるときは 1 PR）。
