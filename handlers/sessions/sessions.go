// ログインとログアウト(GET/POST /login、POST /logout)。
// 試行制限はメール×IP で 5回/15分(loginLimit)。回数は cache 表に置くので、アプリを複数台にしても正しく数えられる。
// 回数は照合の前に数え(rate.Attempt)、成功したらそのメールの分だけ消す。照合の後で数えると(Check→Hit)、
// 同時に送られた分は全部が照合まで進んでしまう。

package sessions

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

var loginLimit = rate.Per(5, 15*time.Minute)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email,
			rule.Required.Message("メールアドレスを入力してください。"),
			rule.Email.Message("メールアドレスの形になっていません。"),
		),
		rule.Field(&f.Password, rule.Required.Message("パスワードを入力してください。")),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	// ★IPだけで数えない。ハッカソン会場のように全員が同じ回線だと、1人の失敗で全員が締め出されるため。
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()

	if _, err := rate.Attempt(r, key, loginLimit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			// 回数は少しずつ戻る(トークンバケット)。5回使い切ると、次の1回までは約3分。
			minutes := max(int(math.Ceil(tooMany.RetryAfter.Minutes())), 1)

			return web.Fail(tooMany.On("email", fmt.Sprintf("ログインの失敗が続いたため、受け付けを止めています。%d分ほど待ってからやり直してください。", minutes)))
		}

		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Invalid("email", "メールアドレスかパスワードが違います。")
	}

	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}
	_ = rate.Clear(r, key)

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	// 戻るボタンでログイン中の画面が見えないようにする。
	inertia.ClearHistory(r)

	return web.Redirect("/")
}
