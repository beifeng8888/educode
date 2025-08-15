package workspaces

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "educode/api/workspaces/v1"
	"educode/internal/controller"
	"educode/internal/dao"
	workspacesservice "educode/internal/service/workspaces"
)

// Update is the controller for updating a workspace.
func (c *ControllerV1) Update(ctx context.Context, req *v1.UpdateReq) (res *v1.UpdateRes, err error) {
	// 1. 从 context 中获取当前用户的 ID
	userId := controller.GetUserIdFromCtx(ctx)

	// 2. 权限验证：确保工作空间存在，并且属于当前用户
	workspace, err := dao.Workspaces.GetWorkspaceById(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if workspace == nil || userId != workspace.UserId {
		return nil, gerror.NewCode(gcode.CodeNotFound)
	}

	// 3. 调用 Service 层来执行更新逻辑
	//    FIX: Call the 'Update' method on a new service instance.
	err = workspacesservice.New().Update(ctx, workspacesservice.UpdateMeta{
		Id:          req.Id,
		Name:        req.WorkspaceName,
		Description: req.Description,
	})
	if err != nil {
		return nil, err
	}

	// 4. 如果一切顺利，返回一个空的成功响应
	res = &v1.UpdateRes{}
	return res, nil
}