package pvcs

import (
	"context"
	"fmt"

	v1 "educode/api/pvcs/v1"
	"educode/internal/consts"
	"educode/internal/logic/pvcs"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) Delete(ctx context.Context, req *v1.DeleteReq) (res *v1.DeleteRes, err error) {
	userId := g.RequestFromCtx(ctx).Session.MustGet(consts.UserId).Uint64()
	fmt.Println(req.Id)
	pvc, err := pvcs.GetOne(ctx, req.Id)
	if err != nil {
		return
	}
	if pvc.UserId != userId {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "Don't delete other's pvc!")
	}
	return nil, pvcs.Delete(ctx, req.Id, req.Force)
}
