package users

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	v1 "educode/api/users/v1"
	"educode/internal/dao"
)

func (c *ControllerV1) Whoami(ctx context.Context, req *v1.WhoamiReq) (res *v1.WhoamiRes, err error) {
	r := g.RequestFromCtx(ctx)
	res = &v1.WhoamiRes{}
	v, err := r.Session.Get(dao.Users.Columns().Username, "")
	if err != nil {
		return
	}
	res.Username = v.String()
	return
}
