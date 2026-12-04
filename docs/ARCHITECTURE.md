# アーキテクチャと設計判断

このテンプレートが「なぜこの形なのか」をまとめます。変えるときは、ここに書いた理由が自分のアプリにも当てはまるかを先に確かめてください。

---

## 1. リクエストの流れ

```mermaid
sequenceDiagram
    participant B as ブラウザ(React)
    participant R as ルート / ミドルウェア
    participant H as ハンドラ
    participant P as ポリシー
    participant A as actions
    participant DB as MySQL
    participant Q as queue ワーカー

    B->>R: POST /tasks/42/completion(Inertia の XHR)
    R->>R: セッション・CSRF・auth.Authenticate
    R->>H: taskcompletions.Store
    H->>DB: model.FromRoute(無ければ 404)
    H->>P: auth.Authorize(models.ManageTask)
    P-->>H: 他人のタスクなら DenyAsNotFound(404)
    H->>A: actions.CompleteTask
    A->>DB: UPDATE tasks
    A->>DB: TaskCompleted → RecordTaskCompletion を jobs 表へ
    H-->>B: リダイレクト → 元のURL → Inertia が props だけ取り直して再描画
    Q->>DB: ジョブを取り出して実行
```

| 層 | 置き場所 | 責務 | 書かないこと |
| --- | --- | --- | --- |
| ルート | `routes/web.go` | URL・名前・ミドルウェアの範囲 | 処理 |
| ハンドラ | `handlers/<resource>/` | 入力の取得 → 認可 → 処理の呼び出し → 応答 | 複数手順の業務ロジック |
| ポリシー | `models/<model>.go` | 「この人がこれを操作できるか」 | DB更新 |
| actions | `actions/<domain>.go` | 複数の入口から使う業務処理、イベント発行 | HTTP の知識 |
| モデル | `models/` | 構造体・スコープ(再利用する検索条件) | 振る舞いの集約(Active Record 的な肥大化) |
| リスナー/ジョブ | `listeners/` `jobs/` | 応答を待たせたくない後続処理 | 応答に必要な処理 |

---

## 2. 設計判断

### 画面は Inertia + React(SPA + API にしない)

- **理由**:ルーティング・認証・認可・バリデーションをサーバー側に一本化できる。JSON API の設計、トークン管理、クライアント側ルーター、サーバー状態のキャッシュが要らない。
- **代償**:ネイティブアプリなど別クライアントからも使うなら、`routes/api.go` に JSON API を別に用意する必要がある。
- **補足**:`EncryptHistory: true`(`bootstrap/app.go`)により、ログアウト後にブラウザの「戻る」で前の利用者の画面が見えない。

### ハンドラは7つの動詞だけ。それ以外は別リソースにする

- 「完了にする」を `tasks.Complete` ではなく `taskcompletions.Store` / `Destroy`(`POST` / `DELETE /tasks/{task}/completion`)にしている。
- **理由**:各パッケージが小さく予測しやすい形に保たれ、ルート名・テスト・権限の置き場所が機械的に決まる。独自動詞は増えるほど一貫性が崩れる。

### 他人のデータは 404

- `models.ManageTask` は所有者以外に `auth.DenyAsNotFound()` を返す。
- **理由**:403 だと「そのIDのデータは存在する」ことが分かり、IDの総当たりで他人のデータの有無を探れてしまう。
- 一覧は `Scope(models.OwnedBy(user.ID))` で最初から自分のものだけを取る。**認証(ログイン済み)と認可(その操作をしてよいか)は別物**で、入力チェックも認可の代わりにはならない。

### 業務処理は `actions/` に、遅い後続処理はキューに

- `actions.CompleteTask` は「更新 + イベント発行」をひとまとめにし、画面・API・コマンドのどこから呼んでも同じ結果にする。
- 通知・集計・外部 API のような後続処理は、`laravel.ListenQueued` でキューに回す。応答時間が外部要因に左右されなくなり、失敗時はリトライできる。
- キューのドライバは **database**(MySQL の `jobs` 表)。Redis を足さずに済み、トランザクションのコミット後にだけ積まれる。

### 一覧:許可リストの絞り込みと決定的な並び順

- `?status=` は `rule.In("open", "completed", "all")` を通ったものだけ使う。不正な値は捨てられて既定値に戻る(400 にしない)。**ユーザー入力を列名や SQL に直接使わない。**
- 並び順は `Latest("created_at").Latest("id")`。同時刻の行があってもページをまたいで重複・欠落しない。
- 完了の切り替えや削除は `web.Back()` で元のURLへ戻すので、絞り込みとページ番号が保たれる。

### クエリは不変(immutable)

- `model.Query[T]()` のメソッドは毎回新しいクエリを返す。`handlers/dashboard` のように、共通の条件を変数に置いて使い回せる。

### マイグレーションは前進のみ

- Laravel for Go には down(巻き戻し)がない。**共有済みのマイグレーションは書き換えず、新しいファイルを足す。**
- MySQL は DDL で暗黙にコミットされるため、1ファイル1テーブル変更にしておく(途中で失敗したときの状態が分かりやすい)。
- 開発中は app コンテナが起動のたびに `migrate --force` を実行する(`docker/dev/serve.sh`)。本番も起動時に当てる(`compose.prod.yml`)。

### 時刻は `date.Now(ctx)`

- `time.Now()` を直接使わない。テストで `client.Travel(...)` すると、アプリ全体の時計がまとめて進む(ログイン試行制限・30日後の自動削除のテストがこれで書ける)。

### テスト:本物の DB、フェイクは外部への副作用だけ

- `tests.New(t)` がテストごとに DB の複製(`<DB名>_test_N`)を使い、終了時に巻き戻す。並列でも互いに干渉しない。
- クエリビルダーはモックしない。キュー・メール・通知などの**外に出ていくもの**だけをフェイクにする(`queuetest.New`)。
- エンドポイントごとに「未ログイン / 他人のデータ / 不正な入力 / 正常系」の4つを押さえる。

### 配線は明示的(自動探索しない)

- ルート・マイグレーション・リスナー・コマンド・定期実行は `bootstrap/app.go` とそれぞれの一覧(`migrations.All` など)に載せたものだけが動く。
- **理由**:何が動いているかがコードを読めば分かる。代償は「書いたのに登録し忘れ」が起きること(`make:migration` は登録まで自動で行う)。

---

## 3. セキュリティの既定値

| 対策 | 実装 |
| --- | --- |
| CSRF | Laravel 標準。Inertia の `<Form>` / `router` が自動でトークンを送る |
| パスワード | bcrypt(`hash.Make`)。`Password` / `RememberToken` は `json:"-"` で画面に出さない |
| 共有 props | `bootstrap/app.go` の `share` で **ID・名前・メールだけ**を詰め直して渡す |
| ログイン試行制限 | メール×IP で 5回/15分(`handlers/sessions`) |
| 本番の鍵 | 見本の `APP_KEY` のまま本番で起動すると panic(`key:generate` だけ例外) |
| CSP | リクエストごとの nonce を付けた `script-src`(`security/csp.go`。開発中も効く)。`app.html` に `<script>` を書くなら `nonce="{{cspNonce}}"` を付ける。`style-src` は絞らない(開発中の Vite が `<style>` を差し込むため) |
| 本番の Host | `APP_URL` 以外の Host ヘッダーは 400(Laravel 標準) |
| プロキシ | `TRUSTED_PROXIES` の範囲からの `X-Forwarded-*` だけを信用 |
| デモページ | 本番では 404(DB の版などを外に出さない) |

---

## 4. 意図的に入れていないもの

| もの | 理由 / 足すなら |
| --- | --- |
| パスワード再設定・メール確認 | メール送信の設定が要る。Laravel 標準の `passwords` / `verification` で足せる(公式 docs の `passwords.md` `verification.md`) |
| Redis | 小〜中規模では MySQL の表(セッション・キャッシュ・キュー)で足りる。`.env` の各 `*_DRIVER` を切り替えるだけで移れる |
| OpenTelemetry | `OTEL_*` の環境変数を設定すればトレースを送れる(公式 docs の `tracing.md`) |
| SSR | ログイン後に使うアプリでは不要。公開ページの検索対策が要るなら `npm run build:ssr` |
| リポジトリ層・DI コンテナ | Laravel for Go の流儀(直接のクエリ + `services.From(ctx)`)に従う。必要になってから足す |
