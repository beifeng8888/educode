package middleware

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

func AuthBySession(r *ghttp.Request) {
	username, err := r.Session.Get("userId")
	if err != nil || username.IsEmpty() {
		r.SetError(gerror.New("auth error, please login first"))
		return
	}
	r.SetCtxVar("userId", username.String())
	r.Middleware.Next()
}
