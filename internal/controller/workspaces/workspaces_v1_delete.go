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

func (c *ControllerV1) Delete(ctx context.Context, req *v1.DeleteReq) (res *v1.DeleteRes, err error) {
	userId := controller.GetUserIdFromCtx(ctx)

	// Authorize
	workspace, err := dao.Workspaces.GetWorkspaceById(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if workspace == nil || userId != workspace.UserId {
		return nil, gerror.NewCode(gcode.CodeNotFound, "workspace not found")
	}

	return nil, workspaces.New().Delete(ctx, req.Id, req.Force)
}
