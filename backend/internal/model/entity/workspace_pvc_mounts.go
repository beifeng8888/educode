// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// WorkspacePvcMounts is the golang structure for table workspace_pvc_mounts.
type WorkspacePvcMounts struct {
	Id          string      `json:"id"          orm:"id"           description:""` //
	WorkspaceId string      `json:"workspaceId" orm:"workspace_id" description:""` //
	PvcId       string      `json:"pvcId"       orm:"pvc_id"       description:""` //
	MountPath   string      `json:"mountPath"   orm:"mount_path"   description:""` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:""` //
}
