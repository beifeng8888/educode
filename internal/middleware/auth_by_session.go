package middleware

import (
	"net/http"

	"github.com/gogf/gf/v2/net/ghttp"
)

func AuthBySession(r *ghttp.Request) {
	username, err := r.Session.Get("userId")
	if err != nil || username.IsEmpty() {
		r.Response.WriteStatusExit(http.StatusUnauthorized)
	}
	r.SetCtxVar("userId", username.String())
	r.Middleware.Next()
}
