package workspaces

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"educode/api/workspaces/v1"
)

func (c *ControllerV1) GetMountList(ctx context.Context, req *v1.GetMountListReq) (res *v1.GetMountListRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
