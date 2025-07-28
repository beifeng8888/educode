package dao

import (
	"context"
	"educode/internal/dao/internal"
	"educode/internal/model/do"
	"educode/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gerror"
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

func (d *workspacePvcMountsDao) Insert(ctx context.Context, workspaceId, pvcId uint64, mountPath string) (uint64, error) {
	res, err := d.Ctx(ctx).Data(do.WorkspacePvcMounts{
		WorkspaceId: workspaceId,
		PvcId:       pvcId,
		MountPath:   mountPath,
	}).Insert()
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, gerror.Wrap(err, "This database don't support lastInsertId")
	}
	return uint64(id), nil
}

func (d *workspacePvcMountsDao) Get(ctx context.Context, mountId uint64) (*entity.WorkspacePvcMounts, error) {
	res := &entity.WorkspacePvcMounts{}
	err := d.Ctx(ctx).Where(do.WorkspacePvcMounts{Id: mountId}).Scan(res)
	return res, err
}
