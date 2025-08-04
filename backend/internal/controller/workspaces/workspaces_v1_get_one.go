package workspaces

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "educode/api/workspaces/v1"
	"educode/internal/controller"
	"educode/internal/dao"
	"educode/internal/service/workspaces"
)

func (c *ControllerV1) GetOne(ctx context.Context, req *v1.GetOneReq) (res *v1.GetOneRes, err error) {
	userId := controller.GetUserIdFromCtx(ctx)

	// Authorize
	workspace, err := dao.Workspaces.GetWorkspaceById(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if workspace == nil || userId != workspace.UserId {
		return nil, gerror.NewCode(gcode.CodeNotFound, "workspace not found")
	}

	mounts, err := workspaces.New().GetMountList(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	env, err := dao.Env2map(workspace.Envs)
	if err != nil {
		return nil, err
	}

	return &v1.GetOneRes{
		Id:                workspace.Id,
		WorkspaceName:     workspace.WorkspaceName,
		Image:             workspace.Image,
		ResourceCpuMilli:  workspace.ResourceCpuMilli,
		ResourceMemoryMb:  workspace.ResourceMemoryMb,
		ResourceStorageGb: workspace.ResourceStorageGb,
		Envs:              env,
		CreatedAt:         workspace.CreatedAt,
		UpdatedAt:         workspace.UpdatedAt,
		Status:            workspace.Status,
		LastRunAt:         workspace.LastRunAt,
		Description:       workspace.Description,
		PvcsMounts:        mounts,
	}, nil
}
