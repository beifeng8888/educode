package workspaces

import (
	"context"
	v1 "educode/api/workspaces/v1"
	"educode/internal/dao"
	"educode/internal/dao/k8s"
	"educode/internal/model/do"
	"educode/internal/model/entity"
	pvcservice "educode/internal/service/pvcs"

	"github.com/gogf/gf/v2/errors/gerror"
)

type Workspaces struct{}

func New() IWorkspaces {
	return &Workspaces{}
}

type CreateMeta struct {
	UserId            uint64
	Name              string
	Image             string
	ResourceCpuMilli  uint
	ResourceMemoryMb  uint
	ResourceStorageGb uint
	Envs              map[string]string
	Pvcs              []v1.Pvc
}

func (w *Workspaces) Create(ctx context.Context, cre CreateMeta) (workspace *entity.Workspaces, err error) {
	envsStr, err := dao.Map2env(cre.Envs)
	if err != nil {
		return nil, gerror.Wrap(err, "failed to convert envs to string")
	}

	createdPvcIds := []uint64{}

	workspacePvcMounts := make([]entity.WorkspacePvcMounts, len(cre.Pvcs))
	for i, pvcReq := range cre.Pvcs {
		var pvcId uint64
		if pvcReq.Create {
			newPvc, createErr := pvcservice.New().Create(ctx, pvcservice.CreateMeta{
				UserId:           cre.UserId,
				PvcName:          pvcReq.PvcName,
				LimitGb:          pvcReq.LimitGb,
				StorageClassName: pvcReq.StorageClassName,
				AccessMode:       pvcReq.AccessMode,
			})
			if createErr != nil {
				for _, id := range createdPvcIds {
					pvcservice.New().Delete(ctx, id, true)
				}
				return nil, gerror.Wrap(createErr, "failed to create new PVC for workspace")
			}
			pvcId = newPvc.Id
			createdPvcIds = append(createdPvcIds, pvcId)
		} else {
			pvcId = pvcReq.Id
		}
		workspacePvcMounts[i] = entity.WorkspacePvcMounts{
			PvcId:     pvcId,
			MountPath: pvcReq.MountPath,
		}
	}

	id, err := dao.Workspaces.InsertWorkspace(ctx, &do.Workspaces{
		UserId:            cre.UserId,
		WorkspaceName:     cre.Name,
		Image:             cre.Image,
		ResourceCpuMilli:  cre.ResourceCpuMilli,
		ResourceMemoryMb:  cre.ResourceMemoryMb,
		ResourceStorageGb: cre.ResourceStorageGb,
		Envs:              envsStr,
	})
	if err != nil {
		for _, pvcId := range createdPvcIds {
			pvcservice.New().Delete(ctx, pvcId, true)
		}
		return nil, gerror.Wrap(err, "failed to insert workspace into database")
	}

	workspace, err = dao.Workspaces.GetWorkspaceById(ctx, uint64(id))
	if err != nil {
		dao.Workspaces.DeleteWorkspaceById(ctx, uint64(id))
		for _, pvcId := range createdPvcIds {
			pvcservice.New().Delete(ctx, pvcId, true)
		}
		return nil, gerror.Wrap(err, "failed to retrieve newly created workspace from database")
	}
	if workspace == nil {
		dao.Workspaces.DeleteWorkspaceById(ctx, uint64(id))
		for _, pvcId := range createdPvcIds {
			pvcservice.New().Delete(ctx, pvcId, true)
		}
		return nil, gerror.New("newly created workspace not found after insertion")
	}

	err = k8s.Get().CreateWorkspace(ctx, workspace, workspacePvcMounts)
	if err != nil {
		dao.Workspaces.DeleteWorkspaceById(ctx, uint64(id))
		for _, pvcId := range createdPvcIds {
			pvcservice.New().Delete(ctx, pvcId, true)
		}
		return nil, gerror.Wrap(err, "failed to create workspace in Kubernetes")
	}
	return workspace, nil
}

func (w *Workspaces) GetList(ctx context.Context, userId uint64) (res []entity.Workspaces, err error) {
	return k8s.Get().GetWorkspaceList(ctx, userId)
}

func (w *Workspaces) GetMountList(ctx context.Context, workspaceId uint64) (res []entity.WorkspacePvcMounts, err error) {
	return k8s.Get().GetWorkspaceMount(ctx, workspaceId)
}
