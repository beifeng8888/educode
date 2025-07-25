package v1

import (
	"educode/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

type GetListReq struct {
	g.Meta `path:"/" method:"get" tags:"Pvcs"`
}

type GetListRes []entity.Pvcs
