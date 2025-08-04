// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Pvcs is the golang structure of table pvcs for DAO operations like Where/Data.
type Pvcs struct {
	g.Meta           `orm:"table:pvcs, do:true"`
	Id               interface{} //
	UserId           interface{} //
	PvcName          interface{} // User-defined
	LimitGb          interface{} //
	StorageClassName interface{} //
	AccessMode       interface{} //
	CreatedAt        *gtime.Time //
	UpdatedAt        *gtime.Time //
	Status           interface{} // Pending, Bound, Lost
}
