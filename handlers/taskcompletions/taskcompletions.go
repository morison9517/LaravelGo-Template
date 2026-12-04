// タスクの「完了」を1つのリソースとして扱う。
//
//	POST   /tasks/{task}/completion … 完了にする
//	DELETE /tasks/{task}/completion … 未完了に戻す
//
// 一覧の絞り込みやページを保ったまま戻れるよう、どちらも web.Back() で返す。
package taskcompletions

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	task, err := authorizedTask(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.CompleteTask(r, &task); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	task, err := authorizedTask(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.ReopenTask(r, &task); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func authorizedTask(r *web.Request) (models.Task, error) {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return models.Task{}, err
	}

	return task, auth.Authorize(r, models.ManageTask(&task))
}
