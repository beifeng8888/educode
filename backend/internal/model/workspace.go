package model

import (
	"educode/internal/model/do"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type WorkspaceCreateInput struct {
	Name           string
	Describe       string
	Template       string // "name:version"
	ValuesOverride g.MapStrAny
	NamespaceID    string
}

type WorkspaceUpdateInput struct {
	ID             string
	Name           *string
	Describe       *string
	Template       *string // "name:version"
	ValuesOverride *g.MapStrAny
}

type WorkspaceGetOutput struct {
	ID             string
	Name           string
	Describe       string
	Username       string
	UserID         string
	Template       string // "name:version"
	TemplateID     string
	NamespaceName  string
	NamespaceID    string
	ValuesOverride g.MapStrAny
	Status         string
	StatusReason   string
	CreatedAt      *gtime.Time
	UpdatedAt      *gtime.Time
	DeletedAt      *gtime.Time
}

type WorkspaceListInput struct {
	Where do.Workspaces
	Page  int
	Size  int
}

type WorkspaceListItem struct {
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Describe      string      `json:"describe"`
	Username      string      `json:"username"`
	UserID        string      `json:"userId"`
	Template      string      `json:"template"`
	TemplateID    string      `json:"templateId"`
	NamespaceName string      `json:"namespaceName"`
	NamespaceID   string      `json:"namespaceId"`
	Status        string      `json:"status"`
	StatusReason  string      `json:"statusReason"`
	CreatedAt     *gtime.Time `json:"createdAt"`
	UpdatedAt     *gtime.Time `json:"updatedAt"`
	DeletedAt     *gtime.Time `json:"deletedAt"`
}

type WorkspaceListOutput struct {
	Items []WorkspaceListItem `json:"items"`
	Total int                 `json:"total"`
}
