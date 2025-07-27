package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type DeleteReq struct {
	g.Meta `path:"/:id" method:"delete" tags:"Pvcs"`
	Id     uint64 `json:"id" v:"required" in:"path"`
	Force  bool   `d:"false" in:"query" dc:"true to force delete"`
}

type DeleteRes struct {
}
