package workspaces

import (
	"context"

	v1 "educode/api/workspaces/v1"
	"educode/internal/controller"
	workspacesservice "educode/internal/service/workspaces"
)

func (c *ControllerV1) Create(ctx context.Context, req *v1.CreateReq) (res *v1.CreateRes, err error) {
	userId := controller.GetUserIdFromCtx(ctx)

	workspace, err := s.Create(ctx, workspacesservice.CreateMeta{
		UserId:            userId,
		Name:              req.WorkspaceName,
		Image:             req.Image,
		ResourceCpuMilli:  req.ResourceCpuMilli,
		ResourceMemoryMb:  req.ResourceMemoryMb,
		ResourceStorageGb: req.ResourceStorageGb,
		Envs:              req.Envs,
		Description:       req.Description,
		Pvcs:              req.Pvcs,
	})
	if err != nil {
		return nil, err
	}

	res = &v1.CreateRes{
		Id: workspace.Id,
	}
	return
}
