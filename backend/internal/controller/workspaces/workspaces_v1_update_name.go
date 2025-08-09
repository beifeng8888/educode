package workspaces

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "educode/api/workspaces/v1"
	"educode/internal/controller"
	"educode/internal/dao"
)

func (c *ControllerV1) UpdateName(ctx context.Context, req *v1.UpdateNameReq) error {
	userId := controller.GetUserIdFromCtx(ctx)

	// Authorize
	workspace, err := dao.Workspaces.GetWorkspaceById(ctx, req.Id)
	if err != nil {
		return err
	}
	if workspace == nil || userId != workspace.UserId {
		return gerror.NewCode(gcode.CodeNotFound)
	}

	// Call service layer
	return s.UpdateName(ctx, req)
}