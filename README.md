# learning-laravel-go

[Laravel Go](https://laravel.com/go)（Laravel チームの Go 製フルスタック枠組み）を学びながら 1 つのアプリを作るリポジトリ。

## 準備

```bash
make setup   # git のフック（整形・秘密・コミットの書式）を有効にする
make check   # 停止条件（いまは docs の検査。M1 から Go と画面の検査も）
make help    # すべての make ターゲット
```

アプリの起動手順は M1（`laravel new --go`）で足す。

## ドキュメント

入口は [docs/README.md](docs/README.md) だけ。エージェント向けは [AGENTS.md](AGENTS.md) / [CLAUDE.md](CLAUDE.md)。
