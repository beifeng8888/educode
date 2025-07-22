package workspaces

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"educode/api/workspaces/v1"
)

func (c *ControllerV1) CreateForwards(ctx context.Context, req *v1.CreateForwardsReq) (res *v1.CreateForwardsRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
