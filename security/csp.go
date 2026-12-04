// Content-Security-Policy:このページで動いてよいスクリプトを、ブラウザに伝える。
// 万一、利用者の入力に <script> が紛れ込んでも、ブラウザが動かさない(XSS の被害を止める最後の壁)。
//
// リクエストごとに使い捨ての合言葉(nonce)を作り、合言葉の付いた <script> だけを許す。
// vite と viteReactRefresh が書くタグには自動で付くので、ふだんは何もしなくてよい。
// ★resources/views/app.html に <script> を直接書くときは nonce="{{cspNonce}}" を付ける。
//
//	付け忘れると、ブラウザの開発者ツールの Console に「Content Security Policy」と出て動かない。
//
// 書き方は Laravel for Go の docs/vite.md「Content Security Policy」のとおり。
package security

import (
	"crypto/rand"

	"go.laravel.com/vite"
	"go.laravel.com/web"
)

// ContentSecurityPolicy は、合言葉の付いたスクリプトだけを動かす。bootstrap/app.go で全体に掛けている。
type ContentSecurityPolicy struct{}

func (ContentSecurityPolicy) Handle(r *web.Request, next web.Next) *web.Response {
	// ★crypto/rand を使う。予測できる乱数だと、攻撃者が合言葉を当てられる。
	nonce := rand.Text()

	res := next(r.WithContext(vite.WithCSPNonce(r.Context(), nonce)))

	// 'strict-dynamic' … 合言葉付きのスクリプトが読み込む部品(画面ごとの JS)も許す。
	// object-src 'none' / base-uri 'none' … プラグインと <base> の書き換えで抜け道を作らせない。
	return res.WithHeader(
		"Content-Security-Policy",
		"script-src 'nonce-"+nonce+"' 'strict-dynamic'; object-src 'none'; base-uri 'none'",
	)
}
