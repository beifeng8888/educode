package workspaces

import (
	"context"

	v1 "educode/api/workspaces/v1"
	"educode/internal/controller"
)

func (c *ControllerV1) GetList(ctx context.Context, req *v1.GetListReq) (res *v1.GetListRes, err error) {
	userId := controller.GetUserIdFromCtx(ctx)
	list, err := s.GetList(ctx, userId)
	if err != nil {
		return nil, err
	}
	r := v1.GetListRes(list)
	return &r, nil
}
