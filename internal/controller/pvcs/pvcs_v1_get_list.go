package pvcs

import (
	"context"

	v1 "educode/api/pvcs/v1"
	"educode/internal/controller"
)

func (c *ControllerV1) GetList(ctx context.Context, req *v1.GetListReq) (res *v1.GetListRes, err error) {
	userId := controller.GetUserIdFromCtx(ctx)
	pvc, err := s.GetList(ctx, userId)
	return (*v1.GetListRes)(&pvc), err
}
