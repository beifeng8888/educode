// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Pvcs is the golang structure for table pvcs.
type Pvcs struct {
	Id               uint64      `json:"id"               orm:"id"                 description:""`                     //
	UserId           uint64      `json:"userId"           orm:"user_id"            description:""`                     //
	PvcName          string      `json:"pvcName"          orm:"pvc_name"           description:"User-defined"`         // User-defined
	LimitGb          uint        `json:"limitGb"          orm:"limit_gb"           description:""`                     //
	StorageClassName string      `json:"storageClassName" orm:"storage_class_name" description:""`                     //
	AccessMode       string      `json:"accessMode"       orm:"access_mode"        description:""`                     //
	CreatedAt        *gtime.Time `json:"createdAt"        orm:"created_at"         description:""`                     //
	UpdatedAt        *gtime.Time `json:"updatedAt"        orm:"updated_at"         description:""`                     //
	Status           string      `json:"status"           orm:"status"             description:"Pending, Bound, Lost"` // Pending, Bound, Lost
}
