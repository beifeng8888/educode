package forwardauth

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"educode/api/forwardauth/v1"
)

func (c *ControllerV1) Forwardauth(ctx context.Context, req *v1.ForwardauthReq) (res *v1.ForwardauthRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
