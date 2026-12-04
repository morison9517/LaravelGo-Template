// アプリの配線:ルート・ミドルウェア・DB・マイグレーション・キュー・定期実行・リスナー。
// Laravel for Go は自動探索をしない。ここ(と各一覧)に載せたものだけが動く。
// 全員に影響するファイルなので、チームで作っているときは変更を先に共有する。

package bootstrap

import (
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/security"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: refuseExampleKeyInProduction,
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = trustedProxies()

			// 合言葉(nonce)の付いたスクリプトだけを動かす。理由は security/csp.go。
			m.Global.Append(security.ContentSecurityPolicy{})

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{mysql.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

// share = 全ページに配る情報。React側では usePage().props で読める。
// ★user は ID・名前・メールだけに詰め直して渡す。モデルをそのまま渡すと、列を足したときに画面へ漏れうるため。
func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"user":   nil,
	}

	if user := models.CurrentUser(r); user != nil {
		props["user"] = map[string]any{"id": user.ID, "name": user.Name, "email": user.Email}
	}

	return props, nil
}

// ★本番の鍵が見本のままなら、起動を止める。
// .env.example の APP_KEY は誰でも読めるので、そのまま本番に出すとログイン状態を偽造される。
// 新しい鍵の作り方は docs/DEPLOY.md。
const exampleAppKey = "base64:ZnJhbWUtbGFyYXZlbC1nby1leGFtcGxlLWtleS0wMDE="

func refuseExampleKeyInProduction(cfg *config.Config, _ *config.Env) {
	if len(os.Args) > 1 && os.Args[1] == "key:generate" {
		return // 鍵を作るコマンドまで止めると、本番用の鍵が作れなくなる...
	}

	if cfg.App.Env == config.Production && (cfg.App.Key == "" || cfg.App.Key == exampleAppKey) {
		panic("APP_KEY が空、または .env.example の見本のままです。本番用の鍵を作って .env に書いてください(docs/DEPLOY.md)")
	}
}

// TRUSTED_PROXIES = Nginx のアドレス範囲。ここから来たヘッダーだけを信用する(空なら誰も信用しない)。
func trustedProxies() []string {
	var proxies []string
	for _, p := range strings.Split(os.Getenv("TRUSTED_PROXIES"), ",") {
		if p = strings.TrimSpace(p); p != "" {
			proxies = append(proxies, p)
		}
	}

	return proxies
}
