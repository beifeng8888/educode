package v1

import (
	"educode/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type Pvc struct {
	Create           bool   `json:"create" v:"required" description:"create new pvc?"`
	Id               string `json:"id" description:"create=false"`
	PvcName          string `json:"pvcName" description:"create=true User-defined"`
	LimitGb          uint   `json:"limitGb" description:"create=true"`
	StorageClassName string `json:"storageClassName" description:"create=true"`
	AccessMode       string `json:"accessMode" description:"create=true"`
	MountPath        string `json:"mountPath" v:"required" description:"the mount path"`
}

type GetOneReq struct {
	g.Meta `path:"/:id" method:"get" tags:"Workspaces"`
	Id     string `json:"id" v:"required" in:"path"`
}

type GetOneRes struct {
	Id                string                      `json:"id"`
	WorkspaceName     string                      `json:"workspaceName"`
	Image             string                      `json:"image" description:"container image"`
	ResourceCpuMilli  uint                        `json:"resourceCpuMilli"`
	ResourceMemoryMb  uint                        `json:"resourceMemoryMb"`
	ResourceStorageGb uint                        `json:"resourceStorageGb"`
	Envs              map[string]string           `json:"envs"`
	CreatedAt         *gtime.Time                 `json:"createdAt"`
	UpdatedAt         *gtime.Time                 `json:"updatedAt"`
	Status            int                         `json:"status" description:"0: Stopped, 1: Running, 2: Restarting"`
	LastRunAt         *gtime.Time                 `json:"lastRunAt"`
	Description       string                      `json:"description"`
	PvcsMounts        []entity.WorkspacePvcMounts `json:"pvcsMounts" dc:"workspace's pvcs"`
	// HttpForwards      []entity.HttpForwards       `json:"httpForwards"`
}

type GetListReq struct {
	g.Meta `path:"/" method:"get" tags:"Workspaces" summary:"/workspaces" dc:"only show basic workspace informations"`
}

type GetListRes []struct {
	Id                string      `json:"id"`
	UserId            string      `json:"userId"`
	WorkspaceName     string      `json:"workspaceName"`
	Image             string      `json:"image"`
	ResourceCpuMilli  uint        `json:"resourceCpuMilli"`
	ResourceMemoryMb  uint        `json:"resourceMemoryMb"`
	ResourceStorageGb uint        `json:"resourceStorageGb"`
	CreatedAt         *gtime.Time `json:"createdAt"`
	UpdatedAt         *gtime.Time `json:"updatedAt"`
	Status            int         `json:"status" description:"0: Stopped, 1: Running, 2: Restarting"` // 0: Stopped, 1: Running, 2: Restarting
	LastRunAt         *gtime.Time
	Description       string
}

type DeleteReq struct {
	g.Meta `path:"/:id" method:"delete" tags:"Workspaces"`
	Id     string `json:"id" v:"required" in:"path"`
	Force  bool   `d:"false" in:"query" dc:"true to force delete"`
}

type DeleteRes struct {
}

type CreateReq struct {
	g.Meta            `path:"/" method:"post" tags:"Workspaces"`
	WorkspaceName     string            `json:"workspaceName" v:"required"`
	Image             string            `json:"image" v:"required"`
	ResourceCpuMilli  uint              `json:"resourceCpuMilli" v:"required"`
	ResourceMemoryMb  uint              `json:"resourceMemoryMb" v:"required"`
	ResourceStorageGb uint              `json:"resourceStorageGb" v:"required"`
	Envs              map[string]string `json:"envs" v:"required"`
	Description       string            `json:"description" d:""`
	Pvcs              []Pvc             `json:"pvcs" v:"required" dc:"workspace's pvcs"`
}

type CreateRes struct {
	Id string `json:"id"`
}

type UpdateNameReq struct{
	g.Meta `path:"/workspaces/:id/name" method:"put" tags:"Workspaces"`
	Id string `json:"id"`
	WorkspaceName     string            `json:"workspaceName" v:"required"`
}

type UpdateNameRes struct{
}

type UpdateDesReq struct{
	g.Meta `path:"/workspaces/:id/description" method:"put" tags:"Workspaces"`
	Id string `json:"id"`
	Description       string            `json:"description" d:""`
}

type UpdateDesRes struct{
}