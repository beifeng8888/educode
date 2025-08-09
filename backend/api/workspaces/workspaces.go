// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package workspaces

import (
	"context"

	"educode/api/workspaces/v1"
)

type IWorkspacesV1 interface {
	GetEnvs(ctx context.Context, req *v1.GetEnvsReq) (res *v1.GetEnvsRes, err error)
	PutEnvs(ctx context.Context, req *v1.PutEnvsReq) (res *v1.PutEnvsRes, err error)
	CreateMount(ctx context.Context, req *v1.CreateMountReq) (res *v1.CreateMountRes, err error)
	GetMountList(ctx context.Context, req *v1.GetMountListReq) (res *v1.GetMountListRes, err error)
	DeleteMount(ctx context.Context, req *v1.DeleteMountReq) (res *v1.DeleteMountRes, err error)
	GetOne(ctx context.Context, req *v1.GetOneReq) (res *v1.GetOneRes, err error)
	GetList(ctx context.Context, req *v1.GetListReq) (res *v1.GetListRes, err error)
	Delete(ctx context.Context, req *v1.DeleteReq) (res *v1.DeleteRes, err error)
	Create(ctx context.Context, req *v1.CreateReq) (res *v1.CreateRes, err error)
	  UpdateDescription(ctx context.Context, req *v1.UpdateDesReq) error
    UpdateName(ctx context.Context, req *v1.UpdateNameReq) error
}
