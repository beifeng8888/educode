// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Templates is the golang structure for table templates.
type Templates struct {
	Id            string      `json:"id"            orm:"id"             description:""` //
	Name          string      `json:"name"          orm:"name"           description:""` //
	Version       string      `json:"version"       orm:"version"        description:""` //
	Content       string      `json:"content"       orm:"content"        description:""` //
	SchemaJson    string      `json:"schemaJson"    orm:"schema_json"    description:""` //
	DefaultValues string      `json:"defaultValues" orm:"default_values" description:""` //
	DeletedAt     *gtime.Time `json:"deletedAt"     orm:"deleted_at"     description:""` //
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"     description:""` //
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"     description:""` //
}
