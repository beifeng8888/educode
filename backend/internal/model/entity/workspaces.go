// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Workspaces is the golang structure for table workspaces.
type Workspaces struct {
	Id             string      `json:"id"             orm:"id"              description:""` //
	Name           string      `json:"name"           orm:"name"            description:""` //
	Describe       string      `json:"describe"       orm:"describe"        description:""` //
	UserId         string      `json:"userId"         orm:"user_id"         description:""` //
	TemplateId     string      `json:"templateId"     orm:"template_id"     description:""` //
	NamespaceId    string      `json:"namespaceId"    orm:"namespace_id"    description:""` //
	ValuesOverride string      `json:"valuesOverride" orm:"values_override" description:""` //
	Status         string      `json:"status"         orm:"status"          description:""` //
	StatusReason   string      `json:"statusReason"   orm:"status_reason"   description:""` //
	DeletedAt      *gtime.Time `json:"deletedAt"      orm:"deleted_at"      description:""` //
	CreatedAt      *gtime.Time `json:"createdAt"      orm:"created_at"      description:""` //
	UpdatedAt      *gtime.Time `json:"updatedAt"      orm:"updated_at"      description:""` //
}
