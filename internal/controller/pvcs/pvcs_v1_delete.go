package pvcs

import (
	"context"

	v1 "educode/api/pvcs/v1"
	"educode/internal/controller"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

func (c *ControllerV1) Delete(ctx context.Context, req *v1.DeleteReq) (res *v1.DeleteRes, err error) {
	userId := controller.GetUserIdFromCtx(ctx)
	pvc, err := s.GetOne(ctx, req.Id)
	if err != nil {
		return
	}
	if pvc.UserId != userId {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "Don't delete other's pvc!")
	}
	return nil, s.Delete(ctx, req.Id, req.Force)
}
