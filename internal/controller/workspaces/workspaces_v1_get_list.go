package workspaces

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	v1 "educode/api/workspaces/v1"
	"educode/internal/dao"
	"educode/internal/model/do"
)

func (c *ControllerV1) GetList(ctx context.Context, req *v1.GetListReq) (res *v1.GetListRes, err error) {
	userId := g.RequestFromCtx(ctx).GetCtxVar("userId").String()
	res = &v1.GetListRes{}
	err = dao.Workspaces.Ctx(ctx).Where(do.Workspaces{UserId: userId}).Scan(res)
	return
}
