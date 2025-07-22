// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// HttpForwards is the golang structure of table http_forwards for DAO operations like Where/Data.
type HttpForwards struct {
	g.Meta        `orm:"table:http_forwards, do:true"`
	Id            interface{} //
	UserId        interface{} //
	WorkspaceId   interface{} //
	TargetService interface{} //
	CreatedAt     *gtime.Time //
	UpdatedAt     *gtime.Time //
}
