package workspaces

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "educode/api/workspaces/v1"
	"educode/internal/controller"
	"educode/internal/dao"
)

func (c *ControllerV1) UpdateDescription(ctx context.Context, req *v1.UpdateDesReq) error {
	userId := controller.GetUserIdFromCtx(ctx)

	// Authorize
	workspace, err := dao.Workspaces.GetWorkspaceById(ctx, req.Id)
	if err != nil {
		return err // 直接返回原始错误
	}
	if workspace == nil || userId != workspace.UserId {
		return gerror.NewCode(gcode.CodeNotFound) // 保持统一错误类型
	}

	// 直接返回服务层结果
	return s.UpdateDescription(ctx, req)
}