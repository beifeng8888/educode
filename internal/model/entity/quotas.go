// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Quotas is the golang structure for table quotas.
type Quotas struct {
	Id             uint64      `json:"id"             orm:"id"               description:""`                   //
	UserId         uint64      `json:"userId"         orm:"user_id"          description:""`                   //
	CpuTotalMilli  uint        `json:"cpuTotalMilli"  orm:"cpu_total_milli"  description:"1000 milli = 1 cpu"` // 1000 milli = 1 cpu
	CpuUsedMilli   uint        `json:"cpuUsedMilli"   orm:"cpu_used_milli"   description:""`                   //
	MemoryTotalMb  uint64      `json:"memoryTotalMb"  orm:"memory_total_mb"  description:""`                   //
	MemoryUsedMb   uint64      `json:"memoryUsedMb"   orm:"memory_used_mb"   description:""`                   //
	StorageTotalGb uint64      `json:"storageTotalGb" orm:"storage_total_gb" description:""`                   //
	StorageUsedGb  uint64      `json:"storageUsedGb"  orm:"storage_used_gb"  description:""`                   //
	CreatedAt      *gtime.Time `json:"createdAt"      orm:"created_at"       description:""`                   //
	UpdatedAt      *gtime.Time `json:"updatedAt"      orm:"updated_at"       description:""`                   //
}
