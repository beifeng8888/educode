package dao

import (
	"context"
	"educode/internal/dao/internal"
	"educode/internal/model/do"
	"educode/internal/model/entity"
)

// workspacesDao is the data access object for the table workspaces.
// You can define custom methods on it to extend its functionality as needed.
type workspacesDao struct {
	*internal.WorkspacesDao
}

var (
	// Workspaces is a globally accessible object for table workspaces operations.
	Workspaces = workspacesDao{internal.NewWorkspacesDao()}
)

// Add your custom methods and functionality below.

func (w *workspacesDao) Insert(ctx context.Context, workspace entity.Workspaces) error {
	_, err := w.Ctx(ctx).Insert(workspace)
	return err
}

func (w *workspacesDao) UpdateStatus(ctx context.Context, id, status, statusReason string) error {
	_, err := w.Ctx(ctx).Where(do.Workspaces{Id: id}).Update(do.Workspaces{Status: status, StatusReason: statusReason})
	return err
}

func (w *workspacesDao) Delete(ctx context.Context, id string) error {
	_, err := w.Ctx(ctx).Where(do.Workspaces{Id: id}).Delete()
	return err
}

func (w *workspacesDao) GetOne(ctx context.Context, id string) (*entity.Workspaces, error) {
	var workspace *entity.Workspaces
	err := w.Ctx(ctx).Where(do.Workspaces{Id: id}).Scan(&workspace)
	return workspace, err
}
