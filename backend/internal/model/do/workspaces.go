// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Workspaces is the golang structure of table workspaces for DAO operations like Where/Data.
type Workspaces struct {
	g.Meta         `orm:"table:workspaces, do:true"`
	Id             interface{} //
	Name           interface{} //
	Describe       interface{} //
	UserId         interface{} //
	TemplateId     interface{} //
	NamespaceId    interface{} //
	ValuesOverride interface{} //
	Status         interface{} //
	StatusReason   interface{} //
	DeletedAt      *gtime.Time //
	CreatedAt      *gtime.Time //
	UpdatedAt      *gtime.Time //
}
