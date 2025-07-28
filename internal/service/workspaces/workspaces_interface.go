package workspaces

import (
	"context"
	"educode/internal/model/entity"
)

type IWorkspaces interface {
	Create(ctx context.Context, cre CreateMeta) (workspace *entity.Workspaces, err error)
	GetList(ctx context.Context, userId uint64) (res []entity.Workspaces, err error)
	GetMountList(ctx context.Context, workspaceId uint64) (res []entity.WorkspacePvcMounts, err error)
	Delete(ctx context.Context, workspaceId uint64, force bool) error
}
