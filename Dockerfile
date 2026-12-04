# 本番と同じイメージ（公式 docs の deployment の手順をコンテナにしたもの）。
# 1) 画面の資産を作る → 2) Go の単一バイナリを作る → 3) 最小の実行イメージに置く。

FROM node:26.14.0-slim AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM golang:1.27.4-bookworm AS binary
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

# シェルも管理者も無い実行イメージ（利用者 nonroot = 65532）。
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /srv/app
COPY --from=binary /out/app ./app
COPY --from=assets /src/public ./public
COPY --chown=65532:65532 storage ./storage
ENV APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000
EXPOSE 8000
ENTRYPOINT ["/srv/app/app"]
