package workspaces

import (
	"context"
	v1 "educode/api/workspaces/v1"
	"educode/internal/model/entity"
)

type IWorkspaces interface {
	Create(ctx context.Context, cre CreateMeta) (workspace *entity.Workspaces, err error)
	GetList(ctx context.Context, userId uint64) (res v1.GetListRes, err error)
	GetMountList(ctx context.Context, workspaceId uint64) (res []entity.WorkspacePvcMounts, err error)
	Delete(ctx context.Context, workspaceId uint64, force bool) error
}
