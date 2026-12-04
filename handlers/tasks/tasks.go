// タスクの CRUD。ルートは routes/web.go の route.Resource("tasks", ...)。
// 「完了にする/戻す」は独自の動詞を足さず、別リソース(handlers/taskcompletions)に分けている。
package tasks

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const perPage = 10

// 前後の空白は取り除かれ、空欄は nil になってから届く(Laravel 標準の TrimStrings / ConvertEmptyStrings)。
type TaskInput struct {
	Title string  `json:"title"`
	Notes *string `json:"notes"`
}

func (f *TaskInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title,
			rule.Required.Message("タイトルを入力してください。"),
			rule.Max(255).Message("タイトルは :max 文字までです。"),
		),
		rule.Field(&f.Notes,
			rule.Max(2000).Message("メモは :max 文字までです。"),
		),
	)
}

// 一覧の絞り込み。値は In で許可リストにしたものだけ通す(不正な値は無視され、既定値に戻る)。
type Filters struct {
	Status string `json:"status"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.In("open", "completed", "all")))
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	filters := Filters{Status: "open"}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Task]().Scope(models.OwnedBy(user.ID))
	switch filters.Status {
	case "open":
		query = query.Scope(models.Open)
	case "completed":
		query = query.Scope(models.Completed)
	}

	tasks, err := query.Latest("created_at").Latest("id").Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tasks/Index", inertia.Props{
		"tasks":   tasks.OnEachSide(1),
		"filters": filters,
	})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Tasks/Create")
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[TaskInput]()
	if err != nil {
		return web.Fail(err)
	}

	task := models.Task{UserID: models.CurrentUser(r).ID, Title: input.Title, Notes: input.Notes}
	if err := model.Create(r, &task); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "タスクを追加しました。")

	return web.RedirectRoute("tasks.index")
}

func Edit(r *web.Request) *web.Response {
	task, err := authorizedTask(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tasks/Edit", inertia.Props{"task": task})
}

func Update(r *web.Request) *web.Response {
	task, err := authorizedTask(r)
	if err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[TaskInput]()
	if err != nil {
		return web.Fail(err)
	}

	task.Title = input.Title
	task.Notes = input.Notes
	if err := model.Save(r, &task); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "タスクを更新しました。")

	return web.RedirectRoute("tasks.index")
}

func Destroy(r *web.Request) *web.Response {
	task, err := authorizedTask(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &task); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "タスクを削除しました。")

	return web.Back()
}

func authorizedTask(r *web.Request) (models.Task, error) {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return models.Task{}, err
	}

	return task, auth.Authorize(r, models.ManageTask(&task))
}
