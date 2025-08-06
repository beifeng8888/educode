package dao

import (
	"context"
	"educode/internal/dao/internal"
	"educode/internal/model/do"
	"educode/internal/model/entity"

	"github.com/google/uuid"
)

// workspacePvcMountsDao is the data access object for the table workspace_pvc_mounts.
// You can define custom methods on it to extend its functionality as needed.
type workspacePvcMountsDao struct {
	*internal.WorkspacePvcMountsDao
}

var (
	// WorkspacePvcMounts is a globally accessible object for table workspace_pvc_mounts operations.
	WorkspacePvcMounts = workspacePvcMountsDao{internal.NewWorkspacePvcMountsDao()}
)

func (d *workspacePvcMountsDao) Insert(ctx context.Context, workspaceId, pvcId string, mountPath string) (string, error) {
	newUUID, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}
	mountId := newUUID.String()
	_, err = d.Ctx(ctx).Data(do.WorkspacePvcMounts{
		Id:          mountId,
		WorkspaceId: workspaceId,
		PvcId:       pvcId,
		MountPath:   mountPath,
	}).Insert()
	if err != nil {
		return "", err
	}
	return mountId, nil
}

func (d *workspacePvcMountsDao) Get(ctx context.Context, mountId string) (*entity.WorkspacePvcMounts, error) {
	res := &entity.WorkspacePvcMounts{}
	err := d.Ctx(ctx).Where(do.WorkspacePvcMounts{Id: mountId}).Scan(res)
	return res, err
}
