package cmd

import (
	"context"
	"errors"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"

	"educode/internal/controller/forwardauth"
	"educode/internal/controller/health"
	"educode/internal/controller/proxy"
	"educode/internal/controller/pvcs"
	"educode/internal/controller/users"
	"educode/internal/controller/workspaces"
	k8sdao "educode/internal/dao/k8s"
	"educode/internal/middleware"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start http server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			if err := connDb(); err != nil {
				panic(err.Error())
			}

			k8sdao.Register(k8sdao.New())

			s := g.Server()
			s.Group("/health", func(group *ghttp.RouterGroup) {
				group.Middleware(ghttp.MiddlewareHandlerResponse)
				group.Bind(
					health.NewV1(),
				)
			})
			s.Group("/users", func(group *ghttp.RouterGroup) {
				group.Middleware(ghttp.MiddlewareHandlerResponse)
				group.Bind(
					users.NewV1().Login,
					users.NewV1().Register,
				)
				group.Middleware(middleware.AuthBySession)
				group.Bind(
					users.NewV1().Whoami,
					users.NewV1().GetQuota,
				)
			})
			s.Group("/workspaces", func(group *ghttp.RouterGroup) {
				group.Middleware(
					ghttp.MiddlewareHandlerResponse,
					middleware.AuthBySession,
				)
				group.Bind(workspaces.NewV1())
			})
			s.Group("/pvcs", func(group *ghttp.RouterGroup) {
				group.Middleware(
					ghttp.MiddlewareHandlerResponse,
					middleware.AuthBySession,
				)
				group.Bind(pvcs.NewV1())
			})
			s.Group("/forwardauth", func(group *ghttp.RouterGroup) {
				group.Middleware(
					middleware.AuthBySession,
				)
				group.Bind(forwardauth.NewV1())
			})
			s.BindHandler("/proxy/:id/:port/*path", proxy.ProxyServer)
			s.Run()
			return nil
		},
	}
)

func connDb() error {
	err := g.DB().PingMaster()
	if err != nil {
		return errors.New("fail to connect database")
	}
	return nil
}
