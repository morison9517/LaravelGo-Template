// マイページ。ログイン必須は routes/web.go の auth.Authenticate グループで保証される。
package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const recentLimit = 5

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	// クエリは不変(メソッドごとに新しいクエリを返す)なので、mine を土台に使い回せる。
	mine := model.Query[models.Task]().Scope(models.OwnedBy(user.ID))

	openCount, err := mine.Scope(models.Open).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	completedCount, err := mine.Scope(models.Completed).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	recent, err := mine.Scope(models.Open).Latest("created_at").Latest("id").Limit(recentLimit).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"joinedAt":    user.CreatedAt.Format("2006年1月2日"),
		"stats":       map[string]int{"open": openCount, "completed": completedCount},
		"recentTasks": recent,
	})
}
