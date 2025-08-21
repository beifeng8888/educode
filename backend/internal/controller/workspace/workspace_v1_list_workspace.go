package workspace

import (
	"context"

	v1 "educode/api/workspace/v1"
	"educode/internal/model"
	"educode/internal/model/do"
	"educode/internal/service"
)

func (c *ControllerV1) ListWorkspace(ctx context.Context, req *v1.ListWorkspaceReq) (res *v1.ListWorkspaceRes, err error) {
	r, err := service.Workspace.List(ctx, model.WorkspaceListInput{
		Where: do.Workspaces{UserId: service.Auth.GetUserID(ctx)},
		Page:  req.Page,
		Size:  req.Size,
	})

	return (*v1.ListWorkspaceRes)(r), err
}
