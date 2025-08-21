package users

import (
	"context"

	v1 "educode/api/users/v1"
	"educode/internal/consts"

	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
	r := g.RequestFromCtx(ctx)
	userID, err := s.Login(ctx, req.Username, req.Password)
	if err != nil {
		return
	}
	r.Session.Set(string(consts.KeyUserID), userID)
	return
}
