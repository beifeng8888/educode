package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type GetEnvsReq struct {
	g.Meta `path:"/:id/envs" method:"get" tags:"Workspaces"`
	Id     uint64 `json:"id" v:"required" in:"path"`
}

type GetEnvsRes map[string]string

type PutEnvsReq struct {
	g.Meta `path:"/:id/envs" method:"put" tags:"Workspaces"`
	Id     uint64            `json:"id" v:"required" in:"path"`
	Env    map[string]string `json:"env" v:"required"`
}

type PutEnvsRes struct {
}
