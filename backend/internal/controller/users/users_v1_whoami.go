package users

import (
	"context"

	v1 "educode/api/users/v1"
	"educode/internal/service"
)

func (c *ControllerV1) Whoami(ctx context.Context, req *v1.WhoamiReq) (res *v1.WhoamiRes, err error) {
	res = &v1.WhoamiRes{}
	userID := service.Auth.GetUserID(ctx)
	res.Username, err = s.GetUsername(ctx, userID)
	return
}
