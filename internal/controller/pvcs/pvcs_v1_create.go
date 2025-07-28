package pvcs

import (
	"context"

	v1 "educode/api/pvcs/v1"
	"educode/internal/controller"
	"educode/internal/service/pvcs"
)

func (c *ControllerV1) Create(ctx context.Context, req *v1.CreateReq) (res *v1.CreateRes, err error) {
	pvc, err := s.Create(ctx, pvcs.CreateMeta{
		UserId:           controller.GetUserIdFromCtx(ctx),
		PvcName:          req.PvcName,
		LimitGb:          req.LimitGb,
		StorageClassName: req.StorageClassName,
		AccessMode:       req.AccessMode,
	})
	res = (*v1.CreateRes)(pvc)
	return
}
