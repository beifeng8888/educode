package v1

import (
	"educode/internal/model"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type CreateWorkspaceReq struct {
	g.Meta         `path:"/create" method:"post" tags:"Workspaces" sm:"create" dc:"create workspace by template"`
	Name           string      `json:"name" v:"required" dc:"user-set name"`
	Describe       string      `json:"describe" dc:"user-set describe"`
	Template       string      `json:"template" v:"required" dc:"template name:version to be use"`
	ValuesOverride g.MapStrAny `json:"valuesOverride" v:"required" dc:"workspace config"`
}

type CreateWorkspaceRes struct {
	WorkspaceId string `json:"workspaceId" dc:"return http/200 and id when request is processed"`
}

type GetWorkspaceReq struct {
	g.Meta `path:"/:id" method:"get" tags:"Workspaces" sm:"get one" dc:"get workspace by id"`
	Id     string `json:"id" v:"required" in:"path" dc:"workspace id"`
}

type GetWorkspaceRes struct {
	Id             string      `json:"id" dc:"workspace id"`
	Name           string      `json:"name" dc:"user-set name"`
	Describe       string      `json:"describe" dc:"user-set describe"`
	Username       string      `json:"username"`
	UserId         string      `json:"userId"`
	Template       string      `json:"template" dc:"name:version"`
	TemplateId     string      `json:"templateId"`
	NamespaceName  string      `json:"namespaceName"`
	NamespaceId    string      `json:"namespaceId"`
	ValuesOverride g.MapStrAny `json:"valuesOverride" dc:"workspace config"`
	Status         string      `json:"status" dc:"enum('PENDING','APPLYING','RUNNING','STOPPED','DEGRADED','FAILED','DELETING','DELETED')"`
	StatusReason   string      `json:"statusReason"`
	CreatedAt      *gtime.Time `json:"createdAt"`
	UpdatedAt      *gtime.Time `json:"updatedAt"`
	DeletedAt      *gtime.Time `json:"deletedAt"`
}

type ListWorkspaceReq struct {
	g.Meta `path:"/" method:"get" tags:"Workspaces" sm:"get list" dc:"get workspace"`
	Page   int `json:"page" d:"1" dc:"page 1...n"`
	Size   int `json:"size" d:"10" dc:"size of page"`
}

type ListWorkspaceRes model.WorkspaceListOutput

type DeleteWorkspaceReq struct {
	g.Meta `path:"/:id" method:"delete" tags:"Workspaces" sm:"delete one" dc:"delete workspace by id"`
	Id     string `json:"id" v:"required" in:"path" dc:"workspace id"`
	Force  bool   `json:"force" d:"false" dc:"force delete workspace (and database)?"`
}

type DeleteWorkspaceRes struct{}

type ModifyWorkspaceReq struct {
	g.Meta         `path:"/:id" method:"patch" tags:"Workspaces" sm:"modify one" dc:"modify workspace by id"`
	Id             string       `json:"id" v:"required" in:"path"`
	Name           *string      `json:"name" dc:"user-set name"`
	Describe       *string      `json:"describe" dc:"user-set describe"`
	Template       *string      `json:"template" dc:"template name:version to be use"`
	ValuesOverride *g.MapStrAny `json:"valuesOverride" dc:"workspace config"`
}

type ModifyWorkspaceRes struct{}
