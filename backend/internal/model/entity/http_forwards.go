// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// HttpForwards is the golang structure for table http_forwards.
type HttpForwards struct {
	Id            string      `json:"id"            orm:"id"             description:""` //
	UserId        string      `json:"userId"        orm:"user_id"        description:""` //
	WorkspaceId   string      `json:"workspaceId"   orm:"workspace_id"   description:""` //
	TargetService string      `json:"targetService" orm:"target_service" description:""` //
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"     description:""` //
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"     description:""` //
}
