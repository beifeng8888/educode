package cmd

import (
	"context"
	"errors"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"

	"educode/internal/controller/health"
	"educode/internal/controller/users"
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
			s.Group("/health", func(group *ghttp.RouterGroup) {
				group.Middleware(ghttp.MiddlewareHandlerResponse)
				group.Bind(
					health.NewV1(),
				)
			})
			s.Group("/users", func(group *ghttp.RouterGroup) {
				group.Middleware(ghttp.MiddlewareHandlerResponse)
				group.Bind(
					users.NewV1(),
				)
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
