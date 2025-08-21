package workspace

import (
	"context"

	v1 "educode/api/workspace/v1"
	"educode/internal/service"
)

func (c *ControllerV1) DeleteWorkspace(ctx context.Context, req *v1.DeleteWorkspaceReq) (res *v1.DeleteWorkspaceRes, err error) {
	err = service.Workspace.Delete(ctx, req.Id, req.Force)
	return
}
