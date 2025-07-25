package middleware

import (
	"educode/internal/consts"
	"net/http"

	"github.com/gogf/gf/v2/net/ghttp"
)

func AuthBySession(r *ghttp.Request) {
	username, err := r.Session.Get(consts.UserId)
	if err != nil || username.IsEmpty() {
		r.Response.WriteStatusExit(http.StatusUnauthorized)
	}
	r.Middleware.Next()
}
