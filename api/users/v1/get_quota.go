package v1

import (
	"educode/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

type GetQuotaReq struct {
	g.Meta `path:"/quota" method:"get" tags:"Users"`
}

type GetQuotaRes entity.Quotas
