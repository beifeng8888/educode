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
	CreateForwards(ctx context.Context, req *v1.CreateForwardsReq) (res *v1.CreateForwardsRes, err error)
	GetForwardsList(ctx context.Context, req *v1.GetForwardsListReq) (res *v1.GetForwardsListRes, err error)
	DeleteForwards(ctx context.Context, req *v1.DeleteForwardsReq) (res *v1.DeleteForwardsRes, err error)
	CreateMount(ctx context.Context, req *v1.CreateMountReq) (res *v1.CreateMountRes, err error)
	GetMountList(ctx context.Context, req *v1.GetMountListReq) (res *v1.GetMountListRes, err error)
	DeleteMount(ctx context.Context, req *v1.DeleteMountReq) (res *v1.DeleteMountRes, err error)
	GetOne(ctx context.Context, req *v1.GetOneReq) (res *v1.GetOneRes, err error)
	GetList(ctx context.Context, req *v1.GetListReq) (res *v1.GetListRes, err error)
	Delete(ctx context.Context, req *v1.DeleteReq) (res *v1.DeleteRes, err error)
	Create(ctx context.Context, req *v1.CreateReq) (res *v1.CreateRes, err error)
}
