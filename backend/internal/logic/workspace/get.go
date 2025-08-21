package workspace

import (
	"context"
	"educode/internal/dao"
	"educode/internal/model"
	"educode/internal/service"
	"encoding/json"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

func (w *sWorkspace) Get(ctx context.Context, id string) (output *model.WorkspaceGetOutput, err error) {
	// auth
	ok, err := service.Auth.CheckWorkspace(ctx, id)
	if err != nil {
		g.Log().Warningf(ctx, "Auth failed when get workspace %s: %s", id, err.Error())
		return nil, gerror.NewCode(gcode.CodeInternalError, "Auth failed")
	}
	if !ok {
		return nil, gerror.NewCode(gcode.CodeNotFound)
	}

	var details *workspaceDetails

	err = dao.Workspaces.Ctx(ctx).
		As("w").
		LeftJoin("users u", "w.user_id = u.id").
		LeftJoin("templates t", "w.template_id = t.id").
		LeftJoin("namespaces n", "w.namespace_id = n.id").
		Fields(
			"w.*",
			"u.username",
			"t.name as template_name",
			"t.version as template_version",
			"n.name as namespace_name",
		).
		Where("w.id", id).
		Scan(&details)

	if err != nil {
		g.Log().Warningf(ctx, "Get workspace with joins error: %v", err)
		return nil, gerror.NewCode(gcode.CodeInternalError)
	}
	if details == nil {
		return nil, gerror.NewCode(gcode.CodeNotFound)
	}

	var valuesOverride g.MapStrAny
	err = json.Unmarshal([]byte(details.ValuesOverride), &valuesOverride)
	if err != nil {
		g.Log().Warningf(ctx, "Unmarshal valuesOverride faild on workspace %s: %v", id, err)
	}

	output = &model.WorkspaceGetOutput{
		ID:             details.Id,
		Name:           details.Name,
		Describe:       details.Describe,
		Username:       details.Username,
		UserID:         details.UserId,
		Template:       details.TemplateName + ":" + details.TemplateVersion,
		TemplateID:     details.TemplateId,
		NamespaceName:  details.NamespaceName,
		NamespaceID:    details.NamespaceId,
		ValuesOverride: valuesOverride,
		Status:         details.Status,
		StatusReason:   details.StatusReason,
		CreatedAt:      details.CreatedAt,
		UpdatedAt:      details.UpdatedAt,
		DeletedAt:      details.DeletedAt,
	}
	return output, nil
}
