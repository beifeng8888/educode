// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Templates is the golang structure of table templates for DAO operations like Where/Data.
type Templates struct {
	g.Meta        `orm:"table:templates, do:true"`
	Id            interface{} //
	Name          interface{} //
	Version       interface{} //
	Content       interface{} //
	SchemaJson    interface{} //
	DefaultValues interface{} //
	DeletedAt     *gtime.Time //
	CreatedAt     *gtime.Time //
	UpdatedAt     *gtime.Time //
}
