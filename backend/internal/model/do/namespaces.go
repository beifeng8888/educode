// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Namespaces is the golang structure of table namespaces for DAO operations like Where/Data.
type Namespaces struct {
	g.Meta    `orm:"table:namespaces, do:true"`
	Id        interface{} //
	Name      interface{} //
	UserId    interface{} //
	Labels    interface{} //
	DeletedAt *gtime.Time //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
