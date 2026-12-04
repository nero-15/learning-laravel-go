# learning-laravel-go

[Laravel Go](https://laravel.com/go)（Laravel チームの Go 製フルスタック枠組み）を学びながら 1 つのアプリを作るリポジトリ。

## 動かす

前提: Go 1.27 以上・Node.js（LTS）・[Laravel CLI](https://laravel.com/go/docs/installation)（`curl -fsSL https://laravel.com/install.sh | sh`）。Docker と DB サーバーは要らない（DB は SQLite）。

```bash
cp .env.example .env && laravel key:generate   # 初回だけ（APP_KEY を作る）
npm install                                     # 初回だけ
laravel migrate                                 # storage/database.sqlite を作って表を作る
laravel dev                                     # サーバー・queue worker・Vite → http://127.0.0.1:8000
```

## 開発

```bash
make setup   # git のフック（整形・秘密・コミットの書式）を有効にする（クローンしたら 1 回）
make check   # 停止条件（docs の検査・gofmt・go vet・go test・npm run check・型）
make help    # すべての make ターゲット
```

## ドキュメント

入口は [docs/README.md](docs/README.md) だけ。エージェント向けは [AGENTS.md](AGENTS.md) / [CLAUDE.md](CLAUDE.md)。
