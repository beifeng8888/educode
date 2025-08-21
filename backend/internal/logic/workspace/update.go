package workspace

import (
	"context"
	"educode/internal/consts"
	"educode/internal/dao"
	"educode/internal/infra/tmpl"
	"educode/internal/model"
	"educode/internal/model/do"
	"educode/internal/model/entity"
	"educode/internal/service"
	"encoding/json"
	"fmt"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

func (w *sWorkspace) Update(ctx context.Context, input model.WorkspaceUpdateInput) (err error) {
	// auth
	ok, err := service.Auth.CheckWorkspace(ctx, input.ID)
	if err != nil {
		g.Log().Warningf(ctx, "Auth failed when get workspace %s: %s", input.ID, err.Error())
		return gerror.NewCode(gcode.CodeInternalError, "Auth failed")
	}
	if !ok {
		return gerror.NewCode(gcode.CodeNotFound)
	}

	var templateID *string
	var templateData *entity.Templates
	if input.Template != nil {
		templateData, err = dao.Templates.GetOneByName(ctx, *input.Template)
		if err != nil {
			g.Log().Warningf(ctx, "Update failed when get template %s: %s", *input.Template, err.Error())
			return gerror.NewCode(gcode.CodeInternalError, "Get template error")
		} else if templateData == nil {
			return gerror.NewCode(gcode.CodeNotFound, "Template not found")
		}
		templateID = &templateData.Id
	}

	_, err = dao.Workspaces.Ctx(ctx).Where(do.Workspaces{Id: input.ID}).Update(do.Workspaces{
		Name:           input.Name,
		Describe:       input.Describe,
		TemplateId:     templateID,
		ValuesOverride: input.ValuesOverride,
	})
	if err != nil {
		return gerror.NewCode(gcode.CodeInternalError)
	}

	if input.Template != nil || input.ValuesOverride != nil {
		workspaceData, err := w.Get(ctx, input.ID)
		if err != nil || workspaceData == nil {
			// unknown error
			return gerror.NewCode(gcode.CodeInternalError)
		}
		if templateData == nil {
			templateData, err = dao.Templates.GetOneByID(ctx, workspaceData.TemplateID)
			if err != nil {
				g.Log().Warningf(ctx, "Update failed when get template %s: %s", workspaceData.Template, err.Error())
				return gerror.NewCode(gcode.CodeInternalError, "Get template error")
			} else if templateData == nil {
				return gerror.NewCode(gcode.CodeNotFound, "Template not found")
			}
		}

		var defaultVaules g.MapStrAny
		json.Unmarshal([]byte(templateData.DefaultValues), &defaultVaules)
		docs, err := w.engine.ValidateAndRender(ctx, tmpl.RenderOptions{
			TemplateContent:    templateData.Content,
			DefaultValues:      defaultVaules,
			UserValuesOverride: *input.ValuesOverride,
			PlatformValues: g.MapStrAny{
				"Namespace": workspaceData.NamespaceID,
				"UserID":    workspaceData.UserID,
				"ID":        "w-" + input.ID,
			},
		})

		if err != nil {
			dao.Workspaces.UpdateStatus(ctx, input.ID, consts.WorkspaceStatusFailed, fmt.Sprintf("validate and render failed: %v", err))
			return gerror.New(fmt.Sprintf("validate and render failed: %v", err))
		}

		dao.Workspaces.UpdateStatus(ctx, input.ID, consts.WorkspaceStatusApplying, "Updating")

		err = w.deployer.Apply(ctx, docs)
		if err != nil {
			dao.Workspaces.UpdateStatus(ctx, input.ID, consts.WorkspaceStatusFailed, err.Error())
			return err
		}

		dao.Workspaces.UpdateStatus(ctx, input.ID, consts.WorkspaceStatusRunning, "")
	}

	return nil
}
