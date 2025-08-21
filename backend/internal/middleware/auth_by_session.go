package middleware

import (
	"educode/internal/consts"
	"educode/internal/service"
	"net/http"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func AuthBySession(r *ghttp.Request) {
	userId, err := r.Session.Get(string(consts.KeyUserID))
	if err != nil || userId.IsEmpty() {
		if err != nil {
			g.Log().Warning(r.GetCtx(), "Error when check userId: ", err)
		}
		r.Response.WriteStatusExit(http.StatusUnauthorized)
		return
	}
	r.SetCtx(service.Auth.SetUserID(r.GetCtx(), userId.String()))
	r.Middleware.Next()
}
