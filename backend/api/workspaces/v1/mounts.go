package v1

import (
	"educode/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

type CreateMountReq struct {
	g.Meta `path:"/:wid/mounts" method:"post" tags:"Workspaces"`
	Wid    string `json:"wid" v:"required" in:"path"`
	Pvc    `json:",inline"`
}

type CreateMountRes struct {
}

type GetMountListReq struct {
	g.Meta `path:"/:id/mounts" method:"get" tags:"Workspaces"`
	Id     string `json:"id" v:"required" in:"path"`
}

type GetMountListRes []entity.WorkspacePvcMounts

type DeleteMountReq struct {
	g.Meta `path:"/:wid/mounts/:id" method:"delete" tags:"Workspaces"`
	Wid    string `json:"wid" v:"required" in:"path"`
	Id     string `json:"id" v:"required" in:"path"`
}

type DeleteMountRes struct {
}
