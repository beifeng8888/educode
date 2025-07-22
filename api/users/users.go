// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package users

import (
	"context"

	"educode/api/users/v1"
)

type IUsersV1 interface {
	GetQuota(ctx context.Context, req *v1.GetQuotaReq) (res *v1.GetQuotaRes, err error)
	Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error)
	Register(ctx context.Context, req *v1.RegisterReq) (res *v1.RegisterRes, err error)
	Whoami(ctx context.Context, req *v1.WhoamiReq) (res *v1.WhoamiRes, err error)
}
