// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// WorkspacePvcMounts is the golang structure for table workspace_pvc_mounts.
type WorkspacePvcMounts struct {
	Id          uint64      `json:"id"          orm:"id"           description:""` //
	WorkspaceId uint64      `json:"workspaceId" orm:"workspace_id" description:""` //
	PvcId       uint64      `json:"pvcId"       orm:"pvc_id"       description:""` //
	MountPath   string      `json:"mountPath"   orm:"mount_path"   description:""` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:""` //
}
