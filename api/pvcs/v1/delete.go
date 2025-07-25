package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type DeleteReq struct {
	g.Meta `path:"/:id" method:"delete" tags:"Pvcs"`
	Id     uint64 `v:"required"`
	Force  bool   `d:"false" dc:"true to force delete"`
}

type DeleteRes struct {
}
