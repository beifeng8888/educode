package workspaces

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"educode/api/workspaces/v1"
)

func (c *ControllerV1) PutEnvs(ctx context.Context, req *v1.PutEnvsReq) (res *v1.PutEnvsRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
