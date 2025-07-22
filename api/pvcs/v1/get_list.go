package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type GetListReq struct {
	g.Meta `path:"/" method:"get" tags:"Pvcs"`
}

type GetListRes []Pvcs
