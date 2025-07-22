package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type GetOneReq struct {
	g.Meta `path:"/:id" method:"get" tags:"Pvcs"`
	Id     uint64 `json:"id"`
}

type GetOneRes Pvcs
