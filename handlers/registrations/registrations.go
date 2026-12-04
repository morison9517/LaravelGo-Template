// 新規登録(GET/POST /register)。登録後はそのままログインする。
// パスワードは hash.Make でハッシュにしてから保存する(平文を DB に置かない)。

package registrations

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message("名前を入力してください。"),
			rule.Max(255).Message("名前は :max 文字までです。"),
		),
		rule.Field(&f.Email,
			rule.Required.Message("メールアドレスを入力してください。"),
			rule.Email.Message("メールアドレスの形になっていません。"),
			model.Unique[models.User]().Message("このメールアドレスは登録済みです。"),
		),
		rule.Field(&f.Password,
			rule.Required.Message("パスワードを入力してください。"),
			rule.Min(8).Message("パスワードは :min 文字以上にしてください。"),
			hash.Password.Message("パスワードが長すぎます。"),
			rule.Confirmed.Message("確認用のパスワードが一致しません。"),
		),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Register")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "登録しました。ようこそ!")

	return web.RedirectRoute("dashboard")
}
