// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Workspaces is the golang structure for table workspaces.
type Workspaces struct {
	Id                string      `json:"id"                orm:"id"                  description:""`                                      //
	UserId            string      `json:"userId"            orm:"user_id"             description:""`                                      //
	WorkspaceName     string      `json:"workspaceName"     orm:"workspace_name"      description:""`                                      //
	Image             string      `json:"image"             orm:"image"               description:"container image"`                       // container image
	ResourceCpuMilli  uint        `json:"resourceCpuMilli"  orm:"resource_cpu_milli"  description:""`                                      //
	ResourceMemoryMb  uint        `json:"resourceMemoryMb"  orm:"resource_memory_mb"  description:""`                                      //
	ResourceStorageGb uint        `json:"resourceStorageGb" orm:"resource_storage_gb" description:""`                                      //
	Envs              string      `json:"envs"              orm:"envs"                description:""`                                      //
	CreatedAt         *gtime.Time `json:"createdAt"         orm:"created_at"          description:""`                                      //
	UpdatedAt         *gtime.Time `json:"updatedAt"         orm:"updated_at"          description:""`                                      //
	Status            int         `json:"status"            orm:"status"              description:"0: Stopped, 1: Running, 2: Restarting"` // 0: Stopped, 1: Running, 2: Restarting
	LastRunAt         *gtime.Time `json:"lastRunAt"         orm:"last_run_at"         description:""`                                      //
	Description       string      `json:"description"       orm:"description"         description:""`                                      //
}
