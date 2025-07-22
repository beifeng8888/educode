package workspaces

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"educode/api/workspaces/v1"
)

func (c *ControllerV1) CreateMount(ctx context.Context, req *v1.CreateMountReq) (res *v1.CreateMountRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
