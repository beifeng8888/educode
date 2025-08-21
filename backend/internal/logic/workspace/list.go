package workspace

import (
	"context"
	"educode/internal/dao"
	"educode/internal/model"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

func (w *sWorkspace) List(ctx context.Context, input model.WorkspaceListInput) (output *model.WorkspaceListOutput, err error) {
	output = &model.WorkspaceListOutput{}

	// count
	output.Total, err = dao.Workspaces.Ctx(ctx).Where(input.Where).Count()
	if err != nil {
		g.Log().Warningf(ctx, "Count workspace error: %v", err)
		return nil, gerror.NewCode(gcode.CodeInternalError)
	}

	// get result
	var results []workspaceDetails
	err = dao.Workspaces.Ctx(ctx).
		LeftJoin("users u", "workspaces.user_id = u.id").
		LeftJoin("templates t", "workspaces.template_id = t.id").
		LeftJoin("namespaces n", "workspaces.namespace_id = n.id").
		Where(input.Where).
		OrderDesc("workspaces.created_at").
		Fields(
			"workspaces.*",
			"u.username",
			"t.name as template_name",
			"t.version as template_version",
			"n.name as namespace_name",
		).
		Page(input.Page, input.Size).
		Scan(&results)
	if err != nil {
		g.Log().Warningf(ctx, "List workspace error: %v", err)
		return nil, gerror.NewCode(gcode.CodeInternalError)
	}

	// get template name:version
	output.Items = make([]model.WorkspaceListItem, len(results))
	for idx, result := range results {
		output.Items[idx] = model.WorkspaceListItem{
			ID:            result.Id,
			Name:          result.Name,
			Describe:      result.Describe,
			Username:      result.Username,
			UserID:        result.UserId,
			Template:      result.TemplateName + ":" + result.TemplateVersion,
			TemplateID:    result.TemplateId,
			NamespaceName: result.NamespaceName,
			NamespaceID:   result.NamespaceId,
			Status:        result.Status,
			StatusReason:  result.StatusReason,
			CreatedAt:     result.CreatedAt,
			UpdatedAt:     result.UpdatedAt,
			DeletedAt:     result.DeletedAt,
		}
	}
	return
}
