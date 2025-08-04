package workspaces

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"educode/api/workspaces/v1"
)

func (c *ControllerV1) DeleteMount(ctx context.Context, req *v1.DeleteMountReq) (res *v1.DeleteMountRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
