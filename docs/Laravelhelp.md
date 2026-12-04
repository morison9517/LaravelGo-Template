# Laravel for Go 早見表

このテンプレートでよく書くものだけを、実際のコードの場所と一緒にまとめています。
Laravel(PHP)や他の Go フレームワークとは API が違うので、記事を読むときは注意してください。

> **公式ドキュメント**:<https://laravel.com/go/docs>(英語)。インストール済みの版と同じものが手元にあります。
>
> ```bash
> docker compose exec app go list -m -f '{{.Dir}}/docs' go.laravel.com
> ```

---

## 前提として知っておくこと

| | |
| --- | --- |
| 自動探索しない | ルート・マイグレーション・リスナー・コマンドは `bootstrap/app.go` と各一覧に載せたものだけが動く(`make:migration` `make:job` は登録まで自動) |
| `r` が `context.Context` | ハンドラでは `r` をそのまま DB・キュー・`date.Now` に渡す。ジョブやコマンドでは受け取った `ctx` |
| 失敗は `web.Fail(err)` | 入力エラー(フォームに戻る)・404・403 などを、エラーの種類から自動で振り分ける |
| 時刻は `date.Now(ctx)` | `time.Now()` は使わない(テストで時計を進められなくなる) |
| クエリは不変 | `model.Query[T]()` の各メソッドは新しいクエリを返す。共通条件を変数に置いて使い回せる |

---

## ハンドラ

見本:`handlers/tasks/tasks.go`

```go
func Update(r *web.Request) *web.Response {
	task, err := authorizedTask(r)          // FromRoute(無ければ404)+ auth.Authorize
	if err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[TaskInput]()   // 失敗するとフォームに戻ってエラーが出る
	if err != nil {
		return web.Fail(err)
	}

	task.Title = input.Title
	if err := model.Save(r, &task); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "タスクを更新しました。")
	return web.RedirectRoute("tasks.index")
}
```

| 返すもの | 用途 |
| --- | --- |
| `inertia.Render("Tasks/Index", inertia.Props{...})` | `resources/js/pages/Tasks/Index.tsx` を props 付きで描画 |
| `web.RedirectRoute("tasks.index")` / `web.Redirect("/")` | フォーム送信後は必ずリダイレクト |
| `web.Back()` | 元のURL(クエリ文字列つき)へ戻る |
| `web.JSON(v)` | `routes/api.go` 側の API |
| `web.Abort(http.StatusNotFound)` | エラーページ |

- パッケージは**リソースごと**。関数は `Index / Create / Store / Show / Edit / Update / Destroy` だけ。
- 収まらない操作は別リソースに:「完了にする」= `handlers/taskcompletions` の `Store` / `Destroy`。
- 複数の入口から使う処理は `actions/` に出す(`actions/tasks.go`)。

### ルート

```go
route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
	route.Resource("tasks", routing.Resource{Index: tasks.Index, Store: tasks.Store /* ... */})
	route.Post("/tasks/{task}/completion", taskcompletions.Store).Name("tasks.completion.store")
})
```

`Resource` は `tasks.index` `tasks.store` … の名前と `/tasks/{task}` の形を自動で付けます。`route:list` で確認できます。

---

## 入力

```go
type TaskInput struct {
	Title string  `json:"title"`
	Notes *string `json:"notes"`        // 任意の項目はポインタ(空欄は nil で届く)
}

func (f *TaskInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title,
			rule.Required.Message("タイトルを入力してください。"),
			rule.Max(255).Message("タイトルは :max 文字までです。"),
		),
	)
}
```

- `.Message(...)` を付けないと英語になる。`json` タグ名 = フォームの `name`。
- 前後の空白除去と「空文字 → nil」は標準ミドルウェアが済ませてから届く。
- クエリ文字列は `r.QueryInto(&filters)`。不正な値は捨てられて初期値が残る(`handlers/tasks` の `Filters`)。
- メールアドレスの小文字化は `transform:"lowercase"`、重複チェックは `model.Unique[models.User]()`(`handlers/registrations`)。

---

## モデルとクエリ

見本:`models/task.go`

```go
type Task struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	Notes       *string    `json:"notes"`          // NULL 可はポインタ
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`  // 関連は遅延読み込みしない。必要なら .With("user")
}

func Open(q *model.Builder[Task]) *model.Builder[Task] { return q.WhereNull("completed_at") }  // スコープ
```

| 操作 | 書き方 |
| --- | --- |
| 一覧 | `model.Query[models.Task]().Scope(models.OwnedBy(id)).Latest("created_at").Latest("id").Get(r)` |
| ページ分け | `...Paginate(r, r.Page(10))`(`page` クエリを読む。並び順は一意になるよう `id` も足す) |
| 件数 | `...Count(r)` |
| URL から1件 | `model.FromRoute[models.Task](r, "task")`(無い・数字でない → 404) |
| 作成 / 更新 / 削除 | `model.Create(r, &t)` / `model.Save(r, &t)` / `model.Delete(r, &t)` |
| 一括削除 | `model.Query[models.Task]().WhereLt("completed_at", cutoff).Delete(ctx)` |

秘密の列(パスワードなど)には `json:"-"` を付ける。付け忘れると Inertia の props に載って画面に届く。

### マイグレーション

```go
schema.Create(ctx, "tasks", func(table *schema.Blueprint) {
	table.ID()
	table.ForeignID("user_id").Constrained().CascadeOnDelete()
	table.String("title")
	table.Timestamp("completed_at").Nullable()
	table.Timestamps()
	table.Index("user_id", "completed_at")
})
```

前進のみ。共有済みのファイルは書き換えない。

---

## 認可

```go
// models/task.go
func ManageTask(task *Task) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID != task.UserID {
			return auth.DenyAsNotFound()   // 403 ではなく 404
		}
		return nil
	}
}

// ハンドラ
if err := auth.Authorize(r, models.ManageTask(&task)); err != nil {
	return web.Fail(err)
}
```

| やりたいこと | 書き方 |
| --- | --- |
| ログイン中のユーザー | `models.CurrentUser(r)`(ゲストは `nil`) |
| ログイン必須 | `routes/web.go` の `auth.Authenticate{}` グループに入れる |
| 画面側でボタンを出し分け | `auth.Can(r, ...)` の結果を props で渡す |

---

## 画面(Inertia + React)

```tsx
<Form action={`/tasks/${task.id}`} method="put">
    {({ errors, processing }) => (
        <>
            <TextField label="タイトル" name="title" defaultValue={task.title} error={errors.title} />
            <button disabled={processing}>保存</button>
        </>
    )}
</Form>
```

- フォームは `<Form>`、ボタン操作は `router.post / router.delete`(CSRF トークンとエラーの受け取りを自動で行う)。
- 画面遷移は `<Link href>`。一覧の操作では `preserveScroll` を付けるとスクロール位置が保たれる。
- props の型は `resources/js/types/models.ts`。全ページ共通の値は `bootstrap/app.go` の `share` と `types/inertia.d.ts` の両方に足す。
- 1回だけ出すメッセージは `inertia.Flash(r, "toast", "...")` → `AppLayout` が表示。

---

## イベント・キュー・定期実行

```go
// actions/tasks.go — 発行側
event.Dispatch(ctx, events.TaskCompleted{TaskID: task.ID, UserID: task.UserID})

// listeners/tasks.go — キューで動くリスナー(イベント → ジョブを作る関数 + Handle)
func QueueTaskCompletion(e events.TaskCompleted) RecordTaskCompletion { ... }
func (j RecordTaskCompletion) Handle(ctx context.Context) error { ... }

// listeners/listeners.go
laravel.ListenQueued(QueueTaskCompletion)

// commands/schedule.go — 名前付き関数にしておくとテストから直接呼べる
s.Call("prune-completed-tasks", actions.PruneCompletedTasks).Daily()
```

- 単独のジョブは `go run . make:job SendReport` → `queue.Dispatch(r, jobs.SendReport{...})`。
- ジョブのフィールドは JSON で保存されるので、モデルそのものより ID を持たせる。
- 開発では `queue` コンテナ、本番では `queue` と `scheduler` コンテナが動く。

---

## テスト

見本:`tests/feature/tasks_test.go`

```go
func TestOtherUsersTasksAreNotFound(t *testing.T) {
	client := tests.New(t)
	intruder := client.Create(factories.User)
	task := client.Create(factories.Task)                 // 別のユーザーのタスク
	client = client.ActingAs(&intruder)                    // ActingAs は新しいクライアントを返す

	client.Delete(fmt.Sprintf("/tasks/%d", task.ID)).AssertNotFound()
	client.AssertModelExists(&task)
}
```

| 道具 | 用途 |
| --- | --- |
| `client.Create(factories.Task.For("user", user).State(factories.CompletedTask))` | 関連・状態つきのデータ |
| `AssertInertia("Tasks/Index").AssertProp("tasks.total", 1)` | 画面と props |
| `From("/tasks?page=2").Delete(...).AssertRedirect("/tasks?page=2")` | `web.Back()` の戻り先 |
| `AssertRedirectBackWithErrors("title")` | 入力エラー |
| `queued := queuetest.New(client)` → `queued.AssertPushed(...)` | キューに積まれたか(実行はしない) |
| `client.Attempt(job).AssertSucceeded()` | ジョブを1回直接実行 |
| `client.Travel(16 * time.Minute)` | 時計を進める |
| `actions.PruneCompletedTasks(client.Context())` | 定期実行の中身を直接呼ぶ |

エンドポイントごとに「未ログイン / 他人のデータ / 不正な入力 / 正常系」を押さえると、抜けが出にくくなります。

---

## AI コーディング支援

`AGENTS.md` と `.agents/skills/` は Laravel 公式が同梱している AI 向けの説明です(英語)。
Claude Code や Cursor はこれを読み、インストール済みの版のドキュメントを確認してから書きます。
このテンプレート固有の約束(日本語のメッセージ、`.env` に触れない等)は `AGENTS.md` の「This Template」にあります。
