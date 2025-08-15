package dao

import (
	"context"
	"educode/internal/dao/internal"
	"educode/internal/model/do"
	"educode/internal/model/entity"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/gogf/gf/v2/frame/g"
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
func (d *workspacesDao) GetWorkspaceByUser(ctx context.Context, userId string) ([]entity.Workspaces, error) {
	workspace := make([]entity.Workspaces, 0)
	err := d.Ctx(ctx).Where(d.Columns().UserId, userId).Scan(&workspace)
	return workspace, err
}

func (d *workspacesDao) InsertWorkspace(ctx context.Context, data *do.Workspaces) (id string, err error) {
	newUUID, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}
	data.Id = newUUID.String()
	_, err = d.Ctx(ctx).Data(data).Insert()
	if err != nil {
		return "", err
	}
	return data.Id.(string), err
}

func (d *workspacesDao) GetWorkspaceById(ctx context.Context, id string) (*entity.Workspaces, error) {
	var workspace *entity.Workspaces
	err := d.Ctx(ctx).Where(d.Columns().Id, id).Scan(&workspace)
	return workspace, err
}

func (d *workspacesDao) DeleteWorkspaceById(ctx context.Context, id string) error {
	_, err := d.Ctx(ctx).Where(d.Columns().Id, id).Delete()
	return err
}

func (d *workspacesDao) UpdateWorkspaceById(ctx context.Context, id string, data g.Map) error {
	_, err := d.Ctx(ctx).Data(data).Where(d.Columns().Id, id).Update()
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
