package workspaces

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"educode/api/workspaces/v1"
)

func (c *ControllerV1) DeleteForwards(ctx context.Context, req *v1.DeleteForwardsReq) (res *v1.DeleteForwardsRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
