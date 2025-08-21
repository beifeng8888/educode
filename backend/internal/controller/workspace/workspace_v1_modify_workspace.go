package workspace

import (
	"context"

	v1 "educode/api/workspace/v1"
	"educode/internal/model"
	"educode/internal/service"
)

func (c *ControllerV1) ModifyWorkspace(ctx context.Context, req *v1.ModifyWorkspaceReq) (res *v1.ModifyWorkspaceRes, err error) {
	err = service.Workspace.Update(ctx, model.WorkspaceUpdateInput{
		ID:             req.Id,
		Name:           req.Name,
		Describe:       req.Describe,
		Template:       req.Template,
		ValuesOverride: req.ValuesOverride,
	})
	return nil, err
}
