package workspace

import (
	"context"
	"educode/internal/consts"
	"educode/internal/dao"
	"educode/internal/infra/tmpl"
	"educode/internal/service"
	"encoding/json"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

func (w *sWorkspace) Delete(ctx context.Context, id string, force bool) (err error) {
	// auth
	ok, err := service.Auth.CheckWorkspace(ctx, id)
	if err != nil {
		g.Log().Warningf(ctx, "Auth failed when get workspace %s: %s", id, err.Error())
		return gerror.NewCode(gcode.CodeInternalError, "Auth failed")
	}
	if !ok {
		return gerror.NewCode(gcode.CodeNotFound)
	}

	workspaceData, err := dao.Workspaces.GetOne(ctx, id)
	if err != nil || workspaceData == nil {
		g.Log().Warningf(ctx, "Get workspace %s failed: %v", id, err)
		return gerror.NewCode(gcode.CodeInternalError)
	}
	templateData, err := dao.Templates.GetOneByID(ctx, workspaceData.TemplateId)
	if err != nil || templateData == nil {
		g.Log().Warningf(ctx, "Get template %s failed: %v", workspaceData.TemplateId, err)
		return gerror.NewCode(gcode.CodeInternalError)
	}

	var deafultValues, valuesOverride g.MapStrAny
	err = json.Unmarshal([]byte(templateData.DefaultValues), &deafultValues)
	if err != nil || deafultValues == nil {
		g.Log().Errorf(ctx, "unmarshal default values failed: %v", err)
		return gerror.NewCode(gcode.CodeInternalError)
	}
	json.Unmarshal([]byte(workspaceData.ValuesOverride), &valuesOverride)
	platformValues := g.MapStrAny{
		"Namespace": workspaceData.NamespaceId,
		"UserID":    service.Auth.GetUserID(ctx),
		"ID":        id,
	}

	docs, err := w.engine.ValidateAndRender(ctx, tmpl.RenderOptions{
		TemplateContent:    templateData.Content,
		SchemaJSON:         []byte(templateData.SchemaJson),
		DefaultValues:      deafultValues,
		UserValuesOverride: valuesOverride,
		PlatformValues:     platformValues,
	})
	if err != nil {
		return gerror.Wrap(err, "Vaildate and render failed")
	}

	dao.Workspaces.UpdateStatus(ctx, id, consts.WorkspaceStatusDeleting, "")

	err = w.deployer.Delete(ctx, docs, force)
	if err != nil {
		dao.Workspaces.UpdateStatus(ctx, id, consts.WorkspaceStatusFailed, err.Error())
	}

	dao.Workspaces.UpdateStatus(ctx, id, consts.WorkspaceStatusDeleted, "")
	if err != nil {
		g.Log().Warning(ctx, "Update status failed when delete: %v", err)
	}

	if force {
		err = dao.Workspaces.Delete(ctx, id)
		if err != nil {
			g.Log().Warningf(ctx, "Delete workspace error: %v", err)
		}
	}
	return nil
}
