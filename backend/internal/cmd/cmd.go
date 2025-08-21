package cmd

import (
	"context"
	"errors"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"

	"educode/internal/controller/health"
	"educode/internal/controller/users"
	"educode/internal/controller/workspace"
	_ "educode/internal/logic/auth"
	_ "educode/internal/logic/workspace"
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

			s := g.Server()
			apiv1 := s.Group("/api/v1")
			apiv1.Middleware(middleware.CORS)
			apiv1.Group("/health", func(group *ghttp.RouterGroup) {
				group.Middleware(ghttp.MiddlewareHandlerResponse)
				group.Bind(
					health.NewV1(),
				)
			})
			apiv1.Group("/users", func(group *ghttp.RouterGroup) {
				group.Middleware(ghttp.MiddlewareHandlerResponse)
				group.Bind(
					users.NewV1().Login,
					users.NewV1().Register,
				)
				group.Middleware(middleware.AuthBySession)
				group.Bind(
					users.NewV1().Whoami,
				)
			})
			apiv1.Group("/workspace", func(group *ghttp.RouterGroup) {
				group.Middleware(
					ghttp.MiddlewareHandlerResponse,
					middleware.AuthBySession,
				)
				group.Bind(workspace.NewV1())
			})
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
