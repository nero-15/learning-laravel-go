# 本番と同じイメージ（公式 docs の deployment の手順をコンテナにしたもの）。
# 1) 画面の資産を作る → 2) Go の単一バイナリを作る → 3) 最小の実行イメージに置く。

FROM node:26.14.0-slim AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
# VITE_* は画面のビルドで焼き込まれるので、ここで渡す（公開してよい値だけ）。
ARG VITE_REVERB_APP_KEY
ARG VITE_REVERB_HOST=localhost
ARG VITE_REVERB_PORT=8080
ARG VITE_REVERB_SCHEME=http
RUN npm run build

FROM golang:1.27.4-bookworm AS binary
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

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
