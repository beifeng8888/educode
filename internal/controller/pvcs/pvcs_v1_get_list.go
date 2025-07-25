package pvcs

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	v1 "educode/api/pvcs/v1"
	"educode/internal/consts"
	"educode/internal/logic/pvcs"
)

func (c *ControllerV1) GetList(ctx context.Context, req *v1.GetListReq) (res *v1.GetListRes, err error) {
	userId := g.RequestFromCtx(ctx).Session.MustGet(consts.UserId).Uint64()
	pvc, err := pvcs.GetList(ctx, userId)
	return (*v1.GetListRes)(&pvc), err
}
