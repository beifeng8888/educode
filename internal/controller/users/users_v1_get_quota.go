package users

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"educode/api/users/v1"
)

func (c *ControllerV1) GetQuota(ctx context.Context, req *v1.GetQuotaReq) (res *v1.GetQuotaRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
