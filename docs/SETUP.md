# 環境構築と日々の操作

手元での開発手順です。本番は [DEPLOY.md](DEPLOY.md)、設計の理由は [ARCHITECTURE.md](ARCHITECTURE.md) を見てください。

---

## 必要なもの

| ツール | 用途 |
| --- | --- |
| [Docker Desktop](https://www.docker.com/products/docker-desktop/) | 開発環境のすべて(Go・Node・MySQL)をコンテナで動かす |
| Git | |
| (任意)Go 1.27+ | VSCode の補完・型チェック用。実行には不要 |
| (任意)[DBeaver](https://dbeaver.io/) | DB の中身を見る |

> Git が初めてなら、Progate の準備記事([Windows](https://prog-8.com/docs/git-env-win) / [Mac](https://prog-8.com/docs/git-env))の1〜4章を先にどうぞ。

---

## 初回セットアップ

```bash
git clone <リポジトリのURL>
cd <リポジトリ名>                    # clone でできたフォルダ。リポジトリと同じ名前(例:LaravelGo-Template)
cp .env.example .env                 # Windows: Copy-Item .env.example .env
docker compose up --build
```

`.env` は書き換えなくても動きます。初回は依存の取得とビルドで5分ほどかかり、次の2行が出たら準備完了です。

```text
app-1   | Server running at `http://[::]:8001`. Press Ctrl+C to stop.
vite-1  |   ➜  Local:   http://localhost:5173/
```

<http://localhost:8001> で環境チェックのページ(「セットアップ完了 🎉」)が出れば成功です。
動作確認用のデータを入れるとタスク画面も試せます。

```bash
docker compose exec app go run . db:seed     # test@example.com / password でログイン
```

> 開くのは **8001**(アプリ)です。5173 は JS / CSS を配る Vite の開発サーバーで、直接開くものではありません。

### コンテナの構成

| サービス | 役割 | ホスト側ポート |
| --- | --- | --- |
| `app` | Laravel for Go。air が `.go` の保存を検知して再ビルド → マイグレーション → 再起動 | 8001 |
| `queue` | キューのワーカー(`queue:work`)。`.go` の保存で同じく再ビルド | ― |
| `db` | MySQL 8.4。データは名前付きボリュームに残る | 3311 |
| `vite` | Vite 開発サーバー(HMR) | 5173 |

---

## 日々の操作

```bash
docker compose up -d            # 起動(バックグラウンド)
docker compose logs -f app      # ログ(queue / vite / db も同様)
docker compose down             # 停止(DB のデータは残る)
docker compose exec app bash    # app コンテナに入る
```

| 変更したもの | 反映 |
| --- | --- |
| `resources/` の `.tsx` `.css` | 保存した瞬間(HMR。入力中のフォームも保たれる) |
| `.go` | 保存 → 数秒で再ビルド・未適用のマイグレーションを実行・再起動 → ブラウザを再読み込み |
| `.env` | 保存 → app が再ビルドされる。`DB_*` を変えたときは DB の作り直しが必要(下記) |
| `package.json` `Dockerfile` `compose.yml` | `docker compose up --build` |

### よく使うコマンド

| やりたいこと | コマンド |
| --- | --- |
| ルート一覧 | `docker compose exec app go run . route:list` |
| マイグレーションを作る | `docker compose exec app go run . make:migration create_posts_table` |
| マイグレーションの状態 | `docker compose exec app go run . migrate:status` |
| DB を作り直してシード(データは消える) | `docker compose exec app go run . migrate:fresh --seed` |
| 定期実行の一覧 | `docker compose exec app go run . schedule:list` |
| 失敗したジョブ | `docker compose exec app go run . queue:failed` |
| コマンド一覧 | `docker compose exec app go run . list` |

---

## データベース

### マイグレーション

`make:migration` でファイルを作ると、`database/migrations/migrations.go` への登録まで自動で行われます。保存すれば app が当てます。

- 前進のみ(down はない)。**共有済みのファイルは書き換えず、新しいファイルを足す**
- MySQL は DDL で暗黙にコミットされるので、1ファイルで1テーブルの変更に留める

### シーダー

`database/seeders/seeders.go`。`test@example.com` のユーザーと、未完了18件・完了6件のタスクを作ります。
faker の Seed を固定しているので、何度作り直しても同じ内容になります。

### DBeaver で接続する

| 項目 | 値 |
| --- | --- |
| ホスト / ポート | `localhost` / **3311** |
| データベース | `.env` の `DB_NAME`(既定 `hack_app`) |
| ユーザー / パスワード | `.env` の `DB_USER` / `DB_PASSWORD` |

> 「Public Key Retrieval is not allowed」と出たら、ドライバのプロパティで `allowPublicKeyRetrieval` を `true` に。

### DB がおかしいとき

```bash
docker compose exec app go run . migrate:fresh     # 全テーブルを消して当て直す(データは消える)
docker compose down -v && docker compose up        # ボリュームごと作り直す(データは消える)
```

---

## テストと品質チェック

CI(`.github/workflows/ci.yml`)と同じ内容です。

```bash
docker compose exec app go test ./...                        # 絞るなら -run Tasks。CI は -race 付き
docker compose exec app go vet ./...
docker compose exec app sh -c 'gofmt -l $(find . -name "*.go" -not -path "./node_modules/*")'
docker compose exec vite npm run types:check
docker compose exec vite npm run check                       # 自動修正は check:fix
```

- テストはテストごとに `hack_app_test_1` のような DB の複製を使い、終了時に巻き戻します。開発用のデータには触れません。
- 複製を作る権限は、DB ボリュームを初めて作るときに `docker/mysql/init/` が付与します。
- テストの書き方は [Laravelhelp.md](Laravelhelp.md#テスト) と `tests/feature/tasks_test.go` を参照。

---

## 依存を追加・更新する

```bash
docker compose exec app go get <module>
docker compose exec vite npm install <package>
```

GitHub に置くと、`.github/dependabot.yml` により月1回、更新のプルリクエストが届きます(Go / npm / Docker / Actions)。

`package.json` の `overrides` は、依存の中の依存の版を指定する欄です。
`@modelcontextprotocol/server` と `ws` は、`npm audit` で見つかった脆弱性(古い版)を避けるために修正済みの版を指定しています。
元のパッケージ(`vgpu` / `vite-plus`)が修正版に追いついたら、この2行は消して構いません。`npm audit` で確認できます。

```bash
docker compose exec vite npm audit
```

> **Laravel for Go(`go.laravel.com`)は 1.0 前のベータです。** 0.2 → 0.3 のような更新では API が変わることがあります。
> 上げる前に、新しい版に同梱の `docs/upgrade.md` を読んでください。
>
> ```bash
> docker compose exec app go list -m -f '{{.Dir}}/docs' go.laravel.com
> ```

---

## トラブルシューティング

### 画面が真っ白

ほぼ確実に Vite が動いていません。`docker compose ps` と `docker compose logs vite` を確認してください。
初回や `down -v` の直後は、vite コンテナの `npm install` が終わるまで(数分)白いままです。

それでも直らないときは `public/hot` が残っていないか確認し、あれば消してください。
Vite の開発サーバーが動いている印のファイルで、残っていると存在しない開発サーバーを読みに行きます。

### `port is already allocated`

8001 / 3311 / 5173 のどれかが使用中です。Vite を使う別のプロジェクトが 5173 を使っていることがよくあります。

### 入力エラーが英語で出る

ルールに `.Message("...")` を付け忘れています。`handlers/tasks/tasks.go` の `Rules()` が見本です。

### 「419 画面の有効期限が切れました」

CSRF トークンの期限切れです。再読み込みで直ります。フォームを素の `<form>` で書いているとトークンが付かないので、Inertia の `<Form>` か `router` を使ってください。

### `.go` を保存しても反映されない

`docker compose logs -f app` に `build failed` が出ていれば、コンパイルエラーです(直前のビルドが動き続けます)。
何も出ていなければ `docker compose restart app`。

### VSCode で `cannot index r.Validate` などの赤線が出る(動作はする)

gopls が Go 1.27 の構文に追いついていません。ローカルの Go を 1.27 以上にし、コマンドパレット →「Go: Install/Update Tools」で gopls を更新してください。

### テストが `Access denied ... _test_1` で失敗する

DB ボリュームが `docker/mysql/init/` より前に作られています。`docker compose down -v` で作り直してください(データは消えます)。
