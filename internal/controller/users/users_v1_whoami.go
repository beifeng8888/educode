package users

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	v1 "educode/api/users/v1"
)

func (c *ControllerV1) Whoami(ctx context.Context, req *v1.WhoamiReq) (res *v1.WhoamiRes, err error) {
	res = &v1.WhoamiRes{}
	userId := g.RequestFromCtx(ctx).GetCtxVar("userId").Uint64()
	res.Username, err = c.users.GetUsername(ctx, userId)
	return
}
