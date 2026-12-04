# Laravel Go Template

**Laravel for Go + Inertia (React / TypeScript) + MySQL + Docker** で、実務の Web アプリを始めるためのテンプレートです。

認証・認可・CRUD・ページ分け・キュー・定期実行・テスト・CI・本番構成(Nginx / HTTPS)まで、
**「この通りに足していけばいい」と言える形**で一通り入っています。題材は小さなタスク管理です。

```bash
cp .env.example .env            # Windows: Copy-Item .env.example .env
docker compose up --build       # → http://localhost:8001
docker compose exec app go run . db:seed   # 動作確認用データ(test@example.com / password)
```

> 初回は依存の取得とビルドで数分かかります。マイグレーションは起動時(とGoの保存時)に自動で当たります。
> 詰まったら [docs/SETUP.md](docs/SETUP.md)。

---

## 入っているもの

| 領域 | 内容 | 主な場所 |
| --- | --- | --- |
| 画面 | Inertia v3 + React 19 + TypeScript + Tailwind v4。API を書かずにサーバーの値を props で受け取る | `resources/js/` |
| 認証 | 登録・ログイン・ログアウト・ログイン状態の保持。ログイン試行制限(メール×IP で 5回/15分) | `handlers/sessions` `handlers/registrations` |
| 認可 | ポリシー関数。他人のデータは **403 ではなく 404**(存在を漏らさない) | `models/task.go` |
| CRUD のお手本 | タスクの一覧・作成・編集・削除、完了/未完了の切り替え | `handlers/tasks` `handlers/taskcompletions` |
| 一覧 | 許可リスト方式の絞り込み、決定的な並び順でのページ分け | `handlers/tasks` `components/Pagination.tsx` |
| 業務処理 | 複数の入口から呼ぶ処理を `actions/` に分離 | `actions/tasks.go` |
| 非同期 | ドメインイベント → キューで動くリスナー | `events/` `listeners/` |
| 定期実行 | 完了から30日たったタスクを毎日削除 | `commands/schedule.go` |
| DB | MySQL 8.4。前進のみのマイグレーション、ファクトリー、再現性のあるシーダー | `database/` |
| テスト | HTTP 機能テスト・権限境界・キューのフェイク・時間依存の処理。テストごとに隔離された DB | `tests/feature/` |
| 品質 | GitHub Actions で gofmt / go vet / `go test -race` / tsc / lint・format / 本番ビルド | `.github/workflows/ci.yml` |
| 本番 | 多段ビルドの約62MBイメージ、Nginx、Let's Encrypt、見本の `APP_KEY` での起動を拒否 | `compose.prod.yml` `docs/DEPLOY.md` |

| 技術 | 版 |
| --- | --- |
| Go / Laravel for Go | 1.27 / 0.2(**1.0 前のベータ**。上げ方は [docs/SETUP.md](docs/SETUP.md#依存を追加更新する)) |
| Node / React / Inertia / Tailwind / Vite+ | 24 / 19 / 3 / 4 / Vite+ |
| MySQL | 8.4 |
| ポート(ホスト側) | アプリ **8001** / MySQL **3311** / Vite **5173** |

---

## 全体像

```mermaid
flowchart LR
    B[ブラウザ<br/>React + Inertia] -- "初回: HTML / 2回目以降: JSON" --> A
    subgraph Docker["docker compose(開発)"]
        A[app<br/>Laravel for Go] --> D[(db<br/>MySQL 8.4)]
        Q[queue<br/>ワーカー] --> D
        V[vite<br/>開発サーバー / HMR]
    end
    B -. "JS / CSS" .-> V
    A -- "jobs 表に積む" --> D
```

1リクエストの流れ(タスクを完了にする場合):

```
POST /tasks/42/completion
 → routes/web.go             ルート定義(auth.Authenticate グループ = 未ログインは /login へ)
 → handlers/taskcompletions  入力の取得 → model.FromRoute で取得(無ければ404)
 → models.ManageTask         認可(他人のものなら404)
 → actions.CompleteTask      更新 + events.TaskCompleted を発行
 → listeners                 RecordTaskCompletion をキューに積む(queue コンテナが後で実行)
 → web.Back()                元のURL(絞り込み・ページ番号つき)へ戻す → Inertia が差分だけ再描画
```

設計判断とその理由は **[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)** にまとめています。

---

## フォルダの地図

ルート直下のファイルが多く見えますが、**機能を足すときに開くのは ★ の付いた場所だけ**です。
下に行くほど触る頻度が下がります。いちばん下の段は、ツールが読む設定ファイルです。

```
LaravelGo-Template/
│
│ ★ 機能を足すときに触る ─────────────────────────────
├── routes/web.go            画面のルート。api.go は /api/*(JSON)
├── handlers/<resource>/     リソースごとのハンドラ。Index/Create/Store/Show/Edit/Update/Destroy のみ
├── models/                  モデル(構造体)と、そのスコープ・ポリシー
├── actions/                 複数のハンドラ・ジョブ・コマンドから使う業務処理
├── events/ listeners/       ドメインイベントとリスナー(キュー実行可)
├── jobs/ commands/          キューのジョブ / CLI コマンドと定期実行(schedule.go)
├── database/                migrations(前進のみ)/ factories / seeders
├── resources/
│   ├── js/pages/            1ファイル = 1画面。inertia.Render("Tasks/Index") が pages/Tasks/Index.tsx を指す
│   ├── js/components/       部品。js/layouts/ は共通レイアウト
│   ├── js/types/            props の型(models.ts)と全ページ共通の props(inertia.d.ts)
│   ├── css/app.css          Tailwind の入口
│   └── views/app.html       HTML の外枠(1枚だけ)
├── tests/feature/           機能テスト(tests.New(t) で隔離されたアプリとDB)
│
│ 配線(新しいリソースを足したときに数行)─────────────────
├── bootstrap/app.go         ルート・ミドルウェア・マイグレーション・キュー・定期実行の登録。自動探索はしない
├── services/                アプリ全体で使うサービス(services.From(ctx) で取り出す)
├── security/                CSP(全レスポンスに nonce 付きのヘッダーを付ける)
├── main.go                  起動の入口。bootstrap を呼ぶだけ
│
│ 環境・運用(たまに)──────────────────────────────
├── compose.yml              開発(app / queue / db / vite)
├── compose.prod.yml         本番(Nginx・HTTPS)
├── Dockerfile               開発と本番のイメージ
├── docker/                  開発の自動再ビルド(air)・MySQL 初期化・本番 Nginx
├── .env.example             設定の見本。コピーして .env にする
├── docs/                    SETUP / ARCHITECTURE / Laravelhelp / DEPLOY
├── .github/                 CI と Dependabot
├── public/                  そのまま配るファイル(favicon・robots.txt)。build/ は npm run build の出力
├── storage/                 ログ・セッション・アップロード(中身は Git に入れない)
│
│ ツールが読むもの(ふだん開かない)────────────────────
├── go.mod / go.sum                    Go の依存
├── package.json / package-lock.json   npm の依存
├── vite.config.ts / tsconfig.json     Vite と TypeScript の設定
├── .air.toml                Docker を使わず手元で動かすとき用(公式のまま。Docker では docker/dev/ の方を使う)
├── .vscode/                 エディタ設定と推薦拡張
├── AGENTS.md / CLAUDE.md / .agents/   AI エージェント向けの説明とスキル
└── .gitignore ほか          Git・Docker が読む除外設定
```

---

## 機能の足し方(タスク機能をなぞる)

新しいリソース(例:`projects`)は、タスク機能と同じ順で足すと迷いません。

| # | やること | 見本 |
| --- | --- | --- |
| 1 | マイグレーションを作る:`docker compose exec app go run . make:migration create_projects_table` | `database/migrations/2026_12_04_000000_create_tasks_table.go` |
| 2 | モデル・スコープ・ポリシーを書く | `models/task.go` |
| 3 | ファクトリーを書く(テストとシーダーで使う) | `database/factories/task.go` |
| 4 | ハンドラを書く。入力は構造体 + `Rules()`、メッセージは日本語 | `handlers/tasks/tasks.go` |
| 5 | 7つの動詞に収まらない操作は**別リソース**にする(`Publish` などの独自動詞を足さない) | `handlers/taskcompletions/` |
| 6 | ルートを足す:`route.Resource("projects", routing.Resource{...})` | `routes/web.go` |
| 7 | 画面を足す。props の型は `types/models.ts` に | `resources/js/pages/Tasks/` |
| 8 | テストを書く:未ログイン / 他人のデータ / 不正な入力 / 正常系 | `tests/feature/tasks_test.go` |

保存すると app コンテナが再ビルドされ、新しいマイグレーションも当たります。

> 一度共有したマイグレーションは書き換えず、新しいファイルを足してください(当て済みの環境には反映されないため)。

---

## 品質チェック

CI(`.github/workflows/ci.yml`)と同じことを手元で実行できます。

```bash
docker compose exec app sh -c 'gofmt -l $(find . -name "*.go" -not -path "./node_modules/*")'   # 何も出なければOK
docker compose exec app go vet ./...
docker compose exec app go test ./...         # CI では -race(データ競合の検出)付きで実行
docker compose exec vite npm run types:check
docker compose exec vite npm run check          # 自動修正は check:fix
```

テストは `tests.New(t)` ごとに DB の複製(`<DB名>_test_N`)をトランザクションで使い、終了時に巻き戻します。
時刻は `client.Travel(...)` で進められるので、待ち時間のあるテストも一瞬で終わります。

---

## お手本機能を外すとき

タスク機能を残す必要はありません。自分のアプリに置き換えるときは、次をまとめて消します。

- `models/task.go` `actions/tasks.go` `events/tasks.go` `listeners/tasks.go`(`listeners.go` の登録も)
- `handlers/tasks/` `handlers/taskcompletions/` と `routes/web.go` の該当行、`commands/schedule.go` の該当行
- `database/factories/task.go`、シーダーのタスク部分
- `resources/js/pages/Tasks/` `components/TaskForm.tsx`、`Dashboard.tsx` と `AppLayout.tsx` のタスク部分
- `tests/feature/` の `tasks_` `task_completions_` `prune_completed_tasks_` `dashboard_`

マイグレーションは**消さずに**、`drop_tasks_table` を足して表を落とします(すでに当てた環境があるため)。

起動直後の `/` は環境チェック用のデモページです(本番では 404)。`routes/web.go` の `welcome.Show` を差し替えると消えます。

---

## ドキュメント

| | 内容 |
| --- | --- |
| [docs/SETUP.md](docs/SETUP.md) | 環境構築・日々の操作・DB・テスト・トラブルシューティング |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | リクエストの流れと設計判断(なぜこの形か) |
| [docs/Laravelhelp.md](docs/Laravelhelp.md) | Laravel for Go の書き方の早見表 |
| [docs/DEPLOY.md](docs/DEPLOY.md) | 本番構成・HTTPS・運用 |

フレームワークの公式ドキュメント(英語):<https://laravel.com/go/docs>。
インストール済みの版と同じものが Go のモジュールキャッシュにも入っています([docs/Laravelhelp.md](docs/Laravelhelp.md))。

`AGENTS.md` と `.agents/` は AI コーディング支援向けの説明です(Laravel 公式が同梱。消しても動作に影響しません)。

---

## ライセンス

MIT License([LICENSE.md](LICENSE.md))。もとになった Laravel for Go のひな型も MIT です。
