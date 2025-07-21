package users

import (
	"context"

	v1 "educode/api/users/v1"

	"educode/internal/dao"

	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
	r := g.RequestFromCtx(ctx)
	err = c.users.Login(ctx, req.Username, req.Password)
	if err != nil {
		return
	}
	r.Session.Set(dao.Users.Columns().Username, req.Username)
	return
}
