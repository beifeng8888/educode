package workspaces

import (
	"context"
	v1 "educode/api/workspaces/v1"
	"educode/internal/model/entity"
)

type IWorkspaces interface {
	Create(ctx context.Context, cre CreateMeta) (workspace *entity.Workspaces, err error)
	GetList(ctx context.Context, userId string) (res v1.GetListRes, err error)
	GetMountList(ctx context.Context, workspaceId string) (res []entity.WorkspacePvcMounts, err error)
	Delete(ctx context.Context, workspaceId string, force bool) error
	UpdateName(ctx context.Context, req *v1.UpdateNameReq) error
	UpdateDescription(ctx context.Context, req *v1.UpdateDesReq) error
}
