package pvcs

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	v1 "educode/api/pvcs/v1"
	"educode/internal/consts"
	"educode/internal/logic/pvcs"
)

func (c *ControllerV1) Create(ctx context.Context, req *v1.CreateReq) (res *v1.CreateRes, err error) {
	pvc, err := pvcs.Create(ctx, pvcs.CreateMeta{
		UserId:           g.RequestFromCtx(ctx).Session.MustGet(consts.UserId).Uint64(),
		PvcName:          req.PvcName,
		LimitGb:          req.LimitGb,
		StorageClassName: req.StorageClassName,
		AccessMode:       req.AccessMode,
	})
	res = (*v1.CreateRes)(pvc)
	return
}
