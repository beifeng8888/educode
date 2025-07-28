package workspaces

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "educode/api/workspaces/v1"
	"educode/internal/controller"
	"educode/internal/dao"
)

func (c *ControllerV1) GetMountList(ctx context.Context, req *v1.GetMountListReq) (res *v1.GetMountListRes, err error) {
	userId := controller.GetUserIdFromCtx(ctx)

	// Authorize
	workspace, err := dao.Workspaces.GetWorkspaceById(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if workspace == nil || userId != workspace.UserId {
		return nil, gerror.NewCode(gcode.CodeNotFound, "workspace not found")
	}

	list, err := s.GetMountList(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	r := v1.GetMountListRes(list)
	return &r, nil
}
