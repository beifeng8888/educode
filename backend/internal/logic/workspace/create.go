package workspace

import (
	"context"
	"educode/internal/consts"
	"educode/internal/dao"
	"educode/internal/infra/tmpl"
	"educode/internal/model"
	"educode/internal/model/entity"
	"educode/internal/service"
	"encoding/json"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
)

func (w *sWorkspace) Create(ctx context.Context, input model.WorkspaceCreateInput) (id string, err error) {
	id = uuid.NewString()
	tpl, err := dao.Templates.GetOneByName(ctx, input.Template)
	if err != nil {
		return "", err
	} else if tpl == nil {
		return "", gerror.Newf("template %s not found", input.Template)
	}

	var defaultValues g.MapStrAny
	err = json.Unmarshal([]byte(tpl.DefaultValues), &defaultValues)
	if err != nil {
		g.Log().Errorf(ctx, "unmarshal default values failed: %v", err)
		return "", gerror.NewCode(gcode.CodeInternalError)
	}

	platformValues := g.MapStrAny{
		"Namespace": input.NamespaceID,
		"UserID":    service.Auth.GetUserID(ctx),
		"ID":        "w-" + id,
	}

	doc, err := w.engine.ValidateAndRender(ctx, tmpl.RenderOptions{
		TemplateContent:    tpl.Content,
		SchemaJSON:         []byte(tpl.SchemaJson),
		DefaultValues:      defaultValues,
		UserValuesOverride: input.ValuesOverride,
		PlatformValues:     platformValues,
	})

	if err != nil {
		return "", gerror.Wrap(err, "Vaildate and render failed")
	}

	valuesOverride, _ := json.Marshal(input.ValuesOverride)

	err = dao.Workspaces.Insert(ctx, entity.Workspaces{
		Id:             id,
		Name:           input.Name,
		Describe:       input.Describe,
		UserId:         service.Auth.GetUserID(ctx),
		TemplateId:     tpl.Id,
		NamespaceId:    input.NamespaceID,
		ValuesOverride: string(valuesOverride),
		Status:         consts.WorkspaceStatusPending,
		StatusReason:   "",
	})

	if err != nil {
		return "", gerror.Wrap(err, "Save workspace config error")
	}

	err = w.deployer.Apply(ctx, doc)
	if err != nil {
		dao.Workspaces.UpdateStatus(ctx, id, consts.WorkspaceStatusFailed, err.Error())
	} else {
		dao.Workspaces.UpdateStatus(ctx, id, consts.WorkspaceStatusApplying, "")
	}

	return id, nil
}
