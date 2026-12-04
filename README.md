# learning-laravel-go

[Laravel Go](https://laravel.com/go)（Laravel チームの Go 製フルスタック枠組み）を学びながら 1 つのアプリを作るリポジトリ。

## 動かす

前提は **Docker だけ**（Go・Node・PostgreSQL は手元に要らない）。

```bash
make up      # .env と APP_KEY を作り、DB → migrate → app / queue worker / scheduler を立てる
open http://localhost:8080
make down    # 止める（DB のデータは volume に残る。消すなら make down-volumes）
```

`make up` は本番と同じイメージ（[Dockerfile](Dockerfile)・単一バイナリ・distroless）で動かす。

### コードを書くとき（ホットリロード）

```bash
make dev     # DB だけ Docker で立て、手元の laravel dev で動かす → http://127.0.0.1:8000
```

`make dev` と `make check` は手元に Go 1.27 以上・Node.js 22.18 以上・[Laravel CLI](https://laravel.com/go/docs/installation) が要る。

## 開発

```bash
make setup   # git のフック（整形・秘密・コミットの書式）を有効にする（クローンしたら 1 回）
make check   # 停止条件（docs の検査・gofmt・go vet・go test・npm run check・型）。テストは Docker の DB を使う
make help    # すべての make ターゲット
```

## ドキュメント

入口は [docs/README.md](docs/README.md) だけ。エージェント向けは [AGENTS.md](AGENTS.md) / [CLAUDE.md](CLAUDE.md)。
