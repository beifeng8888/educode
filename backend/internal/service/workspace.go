package service

import (
	"context"
	"educode/internal/model"
)

type IWorkspace interface {
	Create(ctx context.Context, input model.WorkspaceCreateInput) (id string, err error)
	Get(ctx context.Context, id string) (output *model.WorkspaceGetOutput, err error)
	List(ctx context.Context, input model.WorkspaceListInput) (output *model.WorkspaceListOutput, err error)
	Update(ctx context.Context, input model.WorkspaceUpdateInput) (err error)
	Delete(ctx context.Context, id string, force bool) (err error)
}

var Workspace IWorkspace

func RegisterWorkspace(i IWorkspace) {
	Workspace = i
}
