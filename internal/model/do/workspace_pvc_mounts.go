// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// WorkspacePvcMounts is the golang structure of table workspace_pvc_mounts for DAO operations like Where/Data.
type WorkspacePvcMounts struct {
	g.Meta      `orm:"table:workspace_pvc_mounts, do:true"`
	Id          interface{} //
	WorkspaceId interface{} //
	PvcId       interface{} //
	MountPath   interface{} //
	CreatedAt   *gtime.Time //
}
