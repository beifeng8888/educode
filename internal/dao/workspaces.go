package dao

import (
	"context"
	"educode/internal/dao/internal"
	"educode/internal/model/do"
	"educode/internal/model/entity"
	"encoding/json"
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
func (d *workspacesDao) GetWorkspaceByUser(ctx context.Context, userId, workspaceId uint64) (*entity.Workspaces, error) {
	var workspace *entity.Workspaces
	err := d.Ctx(ctx).Where(d.Columns().Id, workspaceId).Where(d.Columns().UserId, userId).Scan(&workspace)
	return workspace, err
}

func (d *workspacesDao) InsertWorkspace(ctx context.Context, data *do.Workspaces) (id int64, err error) {
	result, err := d.Ctx(ctx).Data(data).Insert()
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (d *workspacesDao) GetWorkspaceById(ctx context.Context, id uint64) (*entity.Workspaces, error) {
	var workspace *entity.Workspaces
	err := d.Ctx(ctx).Where(d.Columns().Id, id).Scan(&workspace)
	return workspace, err
}

func (d *workspacesDao) DeleteWorkspaceById(ctx context.Context, id uint64) error {
	_, err := d.Ctx(ctx).Where(d.Columns().Id, id).Delete()
	return err
}

func Env2map(env string) (map[string]string, error) {
	res := make(map[string]string)
	err := json.Unmarshal([]byte(env), &res)
	return res, err
}

func Map2env(m map[string]string) (string, error) {
	str, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(str), err
}
