// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Quotas is the golang structure of table quotas for DAO operations like Where/Data.
type Quotas struct {
	g.Meta         `orm:"table:quotas, do:true"`
	Id             interface{} //
	UserId         interface{} //
	CpuTotalMilli  interface{} // 1000 milli = 1 cpu
	CpuUsedMilli   interface{} //
	MemoryTotalMb  interface{} //
	MemoryUsedMb   interface{} //
	StorageTotalGb interface{} //
	StorageUsedGb  interface{} //
	CreatedAt      *gtime.Time //
	UpdatedAt      *gtime.Time //
}
