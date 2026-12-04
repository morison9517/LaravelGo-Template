// =============================================================================
// handlers/welcome = 起動直後のデモページ「セットアップ完了」(開発中だけ)
//
//   アプリ・DB・マイグレーションが動いているかを、画面で確かめるための環境チェック。
//   ★本番(APP_ENV=production)では 404 を返す。DBの版などを外に見せないため。
//
//   消したいとき:routes/web.go の welcome.Show を自分のハンドラに差し替え、
//   このフォルダと resources/js/pages/Welcome.tsx を消す。
// =============================================================================

package welcome

import (
	"fmt"
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type check struct {
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

func Show(r *web.Request) *web.Response {
	if config.From(r).App.Env == config.Production {
		return web.Abort(http.StatusNotFound)
	}

	return inertia.Render("Welcome", inertia.Props{
		"laravelVersion": laravel.Version,
		"database":       databaseCheck(r),
		"tables":         tablesCheck(r),
	})
}

func databaseCheck(r *web.Request) check {
	version, err := db.SelectOne[string](r, "SELECT VERSION()")
	if err != nil {
		return check{Detail: err.Error()}
	}

	return check{OK: true, Detail: "MySQL " + version}
}

func tablesCheck(r *web.Request) check {
	users, err := model.Query[models.User]().Count(r)
	if err != nil {
		return check{Detail: err.Error()}
	}

	return check{OK: true, Detail: fmt.Sprintf("users 表あり(登録 %d 人)", users)}
}
