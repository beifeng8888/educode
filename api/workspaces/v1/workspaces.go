package v1

import (
	"educode/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type pvc struct {
	Create           bool   `json:"create" v:"required" description:"create new pvc?"`
	Id               uint64 `json:"id"               orm:"id"                 description:"create=false"`
	PvcName          string `json:"pvcName"          orm:"pvc_name"           description:"create=true User-defined"` // User-defined
	LimitGb          uint   `json:"limitGb"          orm:"limit_gb"           description:"create=true"`
	StorageClassName string `json:"storageClassName" orm:"storage_class_name" description:"create=true"`
	AccessMode       string `json:"accessMode"       orm:"access_mode"        description:"create=true"`
	MountPath        string `json:"mountPath"   orm:"mount_path"`
}

type GetOneReq struct {
	g.Meta `path:"/:id" method:"get" tags:"Workspaces"`
	Id     uint64 `json:"id"`
}

type GetOneRes struct {
	Id                uint64 `json:"id"                orm:"id"                  description:""`
	WorkspaceName     string `json:"workspaceName"     orm:"workspace_name"      description:""`
	Image             string `json:"image"             orm:"image"               description:"container image"` // container image
	ResourceCpuMilli  uint   `json:"resourceCpuMilli"  orm:"resource_cpu_milli"  description:""`
	ResourceMemoryMb  uint   `json:"resourceMemoryMb"  orm:"resource_memory_mb"  description:""`
	ResourceStorageGb uint   `json:"resourceStorageGb" orm:"resource_storage_gb" description:""`
	// Envs              string         `json:"envs"              orm:"envs"                description:""`
	CreatedAt    *gtime.Time                 `json:"createdAt"         orm:"created_at"          description:""`
	UpdatedAt    *gtime.Time                 `json:"updatedAt"         orm:"updated_at"          description:""`
	PvcsMounts   []entity.WorkspacePvcMounts `json:"pvcsMounts" dc:"workspace's pvcs"`
	HttpForwards []entity.HttpForwards       `json:"httpForwards"`
}

type GetListReq struct {
	g.Meta `path:"/" method:"get" tags:"Workspaces" summary:"/workspaces" dc:"only show basic workspace informations"`
}

type GetListRes []entity.Workspaces

type DeleteReq struct {
	g.Meta `path:"/:id" method:"delete" tags:"Workspaces"`
	Id     uint64 `json:"id"`
}

type DeleteRes struct {
}

type CreateReq struct {
	g.Meta            `path:"/" method:"post" tags:"Workspaces"`
	Id                uint64            `json:"id"                orm:"id"                  description:""`                //
	WorkspaceName     string            `json:"workspaceName"     orm:"workspace_name"      description:""`                //
	Image             string            `json:"image"             orm:"image"               description:"container image"` // container image
	ResourceCpuMilli  uint              `json:"resourceCpuMilli"  orm:"resource_cpu_milli"  description:""`                //
	ResourceMemoryMb  uint              `json:"resourceMemoryMb"  orm:"resource_memory_mb"  description:""`                //
	ResourceStorageGb uint              `json:"resourceStorageGb" orm:"resource_storage_gb" description:""`                //
	Envs              map[string]string `json:"envs"              orm:"envs"                description:""`                //
	Pvcs              []pvc             `json:"pvcs" dc:"workspace's pvcs"`
}

type CreateRes struct {
	Id uint64 `json:"id"`
}
