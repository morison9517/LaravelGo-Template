// =============================================================================
// routes/web.go = 画面のルート定義(URL → ハンドラ・名前・ミドルウェア)
//
//   リソースを足すときは route.Resource を1つ足し、handlers/<resource>/ にハンドラを書く。
//   手順は README の「機能の足し方」。
//
//   ★.Name("login") などの名前は消さないこと。
//     Laravel が「ログインしていない人をどこへ送るか」をこの名前で探している。
// =============================================================================

package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/taskcompletions"
	"app/handlers/tasks"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	// ★最初のデモ。自分たちのトップページができたら welcome.Show を差し替える。
	route.Get("/", welcome.Show).Name("home")

	// ログインしていない人だけが開けるページ(ログイン済みならマイページへ送られる)
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
	})

	// ログインしている人だけが開けるページ(していなければログイン画面へ送られる)
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Resource("tasks", routing.Resource{
			Index:   tasks.Index,
			Create:  tasks.Create,
			Store:   tasks.Store,
			Edit:    tasks.Edit,
			Update:  tasks.Update,
			Destroy: tasks.Destroy,
		})
		route.Post("/tasks/{task}/completion", taskcompletions.Store).Name("tasks.completion.store")
		route.Delete("/tasks/{task}/completion", taskcompletions.Destroy).Name("tasks.completion.destroy")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
