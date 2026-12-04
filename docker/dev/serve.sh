#!/bin/sh
# air が作り直すたびに呼ぶ起動手順(docker/dev/air-web.toml の entrypoint)。
# 未適用のマイグレーションを当ててからサーバーを起動する。
# ★air は entrypoint の配列を空白でつないで実行するため、sh -c "a && b" の形は引用が壊れる。手順はこのファイルに書く。
set -e

./storage/framework/air/app migrate --force
exec ./storage/framework/air/app
