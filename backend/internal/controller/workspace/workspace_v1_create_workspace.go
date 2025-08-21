package workspace

import (
	"context"

	v1 "educode/api/workspace/v1"
	"educode/internal/consts"
	"educode/internal/model"
	"educode/internal/service"
)

func (c *ControllerV1) CreateWorkspace(ctx context.Context, req *v1.CreateWorkspaceReq) (res *v1.CreateWorkspaceRes, err error) {
	id, err := service.Workspace.Create(ctx, model.WorkspaceCreateInput{
		Name:           req.Name,
		Describe:       req.Describe,
		Template:       req.Template,
		ValuesOverride: req.ValuesOverride,
		NamespaceID:    consts.Namespace,
	})

	if err != nil {
		return nil, err
	}

	return &v1.CreateWorkspaceRes{WorkspaceId: id}, nil
}
