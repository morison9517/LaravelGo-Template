# =============================================================================
# アプリのイメージの作り方(多段ビルド)
#
#   上から順に実行される。Dockerは「前回と同じ工程は結果を再利用」するので、
#   変わりにくい作業(部品のインストール)を先に、よく変わる作業(コードのコピー)を後に書く。
#
#   ▼ このファイルにはステージが5つある
#       base   … Goの共通の土台
#       dev    … 開発用(★開発中に使うのはこれだけ)
#       assets … 本番用に画面(React)を組み立てる工程
#       build  … 本番用にアプリを1個のファイルに固める工程
#       prod   … 本番用の完成品(上の2つの成果物だけを載せる)
#
#     compose.yml で target: dev と指定しているので、開発中は dev だけが作られる。
#     Vite の開発サーバーは Node の公式イメージをそのまま使っている(compose.yml の vite)。
# =============================================================================

# -----------------------------------------------------------------------------
# base = Goの共通の土台
# -----------------------------------------------------------------------------
# ★Goの版は 1.27.4 のように最後の番号まで書く。
#   1.27 とだけ書くと、PCに残っている古い 1.27.x が使われ続け、
#   「Goが古い」と言ってビルドに失敗する(人によって通ったり通らなかったりする)。
FROM golang:1.27.4-bookworm AS base

WORKDIR /app

# CGO_ENABLED=0 = C ライブラリに依存しない静的バイナリにする。本番の小さなイメージでもそのまま動く。
ENV CGO_ENABLED=0 \
    TZ=Asia/Tokyo

# ★go.mod / go.sum だけ先にコピーする。変わらない限り、依存の再ダウンロードが起きない(レイヤーキャッシュ)。
COPY go.mod go.sum ./
RUN go mod download

# -----------------------------------------------------------------------------
# dev = 開発用ステージ(compose.yml の app と queue が使う)
# -----------------------------------------------------------------------------
FROM base AS dev

# air = コードを保存すると自動でビルドし直して再起動してくれる道具。版は固定する。
RUN go install github.com/air-verse/air@v1.67.4

COPY . .

CMD ["air", "-c", "docker/dev/air-web.toml"]

# -----------------------------------------------------------------------------
# assets = 画面(React + Tailwind)を本番用に組み立てる
#   出来上がるのは public/build/ のCSSとJSだけ。Node は本番イメージには入らない。
# -----------------------------------------------------------------------------
FROM node:26-bookworm-slim AS assets

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund

COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
COPY public ./public
RUN npm run build

# -----------------------------------------------------------------------------
# build = アプリを1個の実行ファイルに固める
#   ★HTML の外枠(resources/views)とマイグレーションも、このバイナリに埋め込まれる。
# -----------------------------------------------------------------------------
FROM base AS build

COPY . .

# -ldflags="-s -w" = デバッグ情報を落としてファイルを小さくする。
RUN go build -ldflags="-s -w" -o /out/app .

# -----------------------------------------------------------------------------
# prod = 本番用の完成品(AWSに置くのはこれ)
#   実行ファイル1個 + 組み立て済みの画面 + 書き込み用の storage/ だけ。Go も Node も入っていない。
# -----------------------------------------------------------------------------
FROM alpine:3.23 AS prod

# ca-certificates … 外部サイトへHTTPSで通信するために必要
# tzdata          … 日本時間を扱うために必要(無いとUTCになる)
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -H -u 10001 app

ENV TZ=Asia/Tokyo \
    APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0

WORKDIR /app

COPY --from=build /out/app ./app
COPY --from=assets /app/public ./public
COPY --chown=app:app storage ./storage

# ★root ではなく専用ユーザーで動かす。万一乗っ取られても被害をコンテナ内の一部に留めるため。
USER app

EXPOSE 8001

CMD ["./app"]
