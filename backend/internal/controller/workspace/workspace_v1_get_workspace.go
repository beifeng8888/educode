package workspace

import (
	"context"

	v1 "educode/api/workspace/v1"
	"educode/internal/service"
)

func (c *ControllerV1) GetWorkspace(ctx context.Context, req *v1.GetWorkspaceReq) (res *v1.GetWorkspaceRes, err error) {
	output, err := service.Workspace.Get(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.GetWorkspaceRes{
		Id:             output.ID,
		Name:           output.Name,
		Describe:       output.Describe,
		Username:       output.Username,
		UserId:         output.UserID,
		Template:       output.Template,
		TemplateId:     output.TemplateID,
		NamespaceName:  output.NamespaceName,
		NamespaceId:    output.NamespaceID,
		ValuesOverride: output.ValuesOverride,
		Status:         output.Status,
		StatusReason:   output.StatusReason,
		CreatedAt:      output.CreatedAt,
		UpdatedAt:      output.UpdatedAt,
		DeletedAt:      output.DeletedAt,
	}, nil
}
