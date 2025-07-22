package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type DeleteReq struct {
	g.Meta `path:"/" method:"delete" tags:"Pvcs"`
	Id     uint64 `json:"id"`
}

type DeleteRes struct {
}
