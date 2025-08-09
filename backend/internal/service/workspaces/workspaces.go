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
	"github.com/gogf/gf/v2/frame/g"
)

type Workspaces struct{}

func New() IWorkspaces {
	return &Workspaces{}
}

type CreateMeta struct {
	UserId            string
	Name              string
	Image             string
	ResourceCpuMilli  uint
	ResourceMemoryMb  uint
	ResourceStorageGb uint
	Envs              map[string]string
	Description       string
	Pvcs              []v1.Pvc
}

func (w *Workspaces) Create(ctx context.Context, cre CreateMeta) (workspace *entity.Workspaces, err error) {
	envsStr, err := dao.Map2env(cre.Envs)
	if err != nil {
		return nil, gerror.Wrap(err, "failed to convert envs to string")
	}

	workspaceId, err := dao.Workspaces.InsertWorkspace(ctx, &do.Workspaces{
		UserId:            cre.UserId,
		WorkspaceName:     cre.Name,
		Image:             cre.Image,
		ResourceCpuMilli:  cre.ResourceCpuMilli,
		ResourceMemoryMb:  cre.ResourceMemoryMb,
		ResourceStorageGb: cre.ResourceStorageGb,
		Envs:              envsStr,
		Description:       cre.Description,
	})
	if err != nil {
		return nil, gerror.Wrap(err, "failed to insert workspace into database")
	}
	workspace, err = dao.Workspaces.GetWorkspaceById(ctx, workspaceId)
	if err != nil {
		g.Log().Errorf(ctx, "Failed to get the newly created workspace: %v", err)
		return nil, gerror.Wrap(err, "Failed to get the newly created workspace")
	}

	createdPvcIds := []string{}

	workspacePvcMounts := make([]entity.WorkspacePvcMounts, len(cre.Pvcs))
	for i, pvcReq := range cre.Pvcs {
		var pvcId string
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
				dao.Workspaces.DeleteWorkspaceById(ctx, workspaceId)
				return nil, gerror.Wrap(createErr, "failed to create new PVC for workspace")
			}
			pvcId = newPvc.Id
			createdPvcIds = append(createdPvcIds, pvcId)
		} else {
			pvcId = pvcReq.Id
		}
		workspacePvcMounts[i].Id, err = dao.WorkspacePvcMounts.Insert(ctx, workspaceId, pvcId, pvcReq.MountPath)
		if err != nil {
			for _, id := range createdPvcIds {
				pvcservice.New().Delete(ctx, id, true)
			}
			dao.Workspaces.DeleteWorkspaceById(ctx, workspaceId)
			return nil, gerror.Wrap(err, "failed to create pvc mount for workspace")
		}
		workspacePvcMounts[i].MountPath = pvcReq.MountPath
		workspacePvcMounts[i].PvcId = pvcId
	}

	err = k8s.Get().CreateSvc(ctx, workspaceId)
	if err != nil {
		dao.Workspaces.DeleteWorkspaceById(ctx, workspaceId)
		for _, pvcId := range createdPvcIds {
			pvcservice.New().Delete(ctx, pvcId, true)
		}
		return nil, gerror.Wrap(err, "failed to create svc in Kubernetes")
	}
	err = k8s.Get().CreateWorkspace(ctx, workspace, workspacePvcMounts)
	if err != nil {
		dao.Workspaces.DeleteWorkspaceById(ctx, workspaceId)
		for _, pvcId := range createdPvcIds {
			pvcservice.New().Delete(ctx, pvcId, true)
		}
		k8s.Get().DeleteSvc(ctx, workspaceId)
		return nil, gerror.Wrap(err, "failed to create workspace in Kubernetes")
	}
	return
}

func (w *Workspaces) GetList(ctx context.Context, userId string) (res v1.GetListRes, err error) {
	workspaces, err := dao.Workspaces.GetWorkspaceByUser(ctx, userId)
	if err != nil {
		return
	}
	res = make(v1.GetListRes, len(workspaces))
	for idx, workspace := range workspaces {
		res[idx].Id = workspace.Id
		res[idx].UserId = workspace.UserId
		res[idx].WorkspaceName = workspace.WorkspaceName
		res[idx].Image = workspace.Image
		res[idx].ResourceCpuMilli = workspace.ResourceCpuMilli
		res[idx].ResourceMemoryMb = workspace.ResourceMemoryMb
		res[idx].ResourceStorageGb = workspace.ResourceStorageGb
		res[idx].CreatedAt = workspace.CreatedAt
		res[idx].UpdatedAt = workspace.UpdatedAt
		res[idx].Status = workspace.Status
		res[idx].LastRunAt = workspace.LastRunAt
		res[idx].Description = workspace.Description
	}
	return
}

func (w *Workspaces) GetMountList(ctx context.Context, workspaceId string) (res []entity.WorkspacePvcMounts, err error) {
	return k8s.Get().GetWorkspaceMount(ctx, workspaceId)
}

func (w *Workspaces) Delete(ctx context.Context, workspaceId string, force bool) error {
	err := dao.Workspaces.DeleteWorkspaceById(ctx, workspaceId)
	if err != nil && !force {
		return err
	}
	err = k8s.Get().DeleteWorkspace(ctx, workspaceId)
	if err != nil && !force {
		return err
	}
	err = k8s.Get().DeleteSvc(ctx, workspaceId)
	return err
}



func (w *Workspaces) UpdateName(ctx context.Context, req *v1.UpdateNameReq) error {
	workspace, err := dao.Workspaces.GetWorkspaceById(ctx, req.Id)
	if err != nil {
		g.Log().Errorf(ctx, "Failed to get workspace by ID: %s, error: %v", req.Id, err)
		return gerror.Wrap(err, "Failed to get workspace")
	}
	if workspace == nil {
		err := gerror.New("Workspace not found")
		g.Log().Errorf(ctx, "Workspace not found: %s", req.Id)
		return err
	}

	err = dao.Workspaces.UpdateName(ctx, req.Id, req.WorkspaceName)
	if err != nil {
		g.Log().Errorf(ctx, "Failed to update workspace name: %s, error: %v", req.Id, err)
		return gerror.Wrap(err, "Failed to update workspace name")
	}

	g.Log().Debugf(ctx, "Successfully updated workspace name: %s", req.Id)
	return nil
}

func (w *Workspaces) UpdateDescription(ctx context.Context, req *v1.UpdateDesReq) error {
	workspace, err := dao.Workspaces.GetWorkspaceById(ctx, req.Id)
	if err != nil {
		g.Log().Errorf(ctx, "Failed to get workspace by ID: %s, error: %v", req.Id, err)
		return gerror.Wrap(err, "Failed to get workspace")
	}
	if workspace == nil {
		err := gerror.New("Workspace not found")
		g.Log().Errorf(ctx, "Workspace not found: %s", req.Id)
		return err
	}

	if req.Description != "" {
		err = dao.Workspaces.UpdateDescription(ctx, req.Id, req.Description)
		if err != nil {
			g.Log().Errorf(ctx, "Failed to update workspace description: %s, error: %v", req.Id, err)
			return gerror.Wrap(err, "Failed to update workspace description")
		}
		g.Log().Debugf(ctx, "Successfully updated workspace description: %s", req.Id)
	}

	return nil
}