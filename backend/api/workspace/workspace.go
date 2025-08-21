// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package workspace

import (
	"context"

	"educode/api/workspace/v1"
)

type IWorkspaceV1 interface {
	CreateWorkspace(ctx context.Context, req *v1.CreateWorkspaceReq) (res *v1.CreateWorkspaceRes, err error)
	GetWorkspace(ctx context.Context, req *v1.GetWorkspaceReq) (res *v1.GetWorkspaceRes, err error)
	ListWorkspace(ctx context.Context, req *v1.ListWorkspaceReq) (res *v1.ListWorkspaceRes, err error)
	DeleteWorkspace(ctx context.Context, req *v1.DeleteWorkspaceReq) (res *v1.DeleteWorkspaceRes, err error)
	ModifyWorkspace(ctx context.Context, req *v1.ModifyWorkspaceReq) (res *v1.ModifyWorkspaceRes, err error)
}
