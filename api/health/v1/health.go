package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type HealthReq struct {
	g.Meta `path:"/" tags:"Health" method:"get" summary:"health check-point"`
}
type HealthRes struct {
	Status string `json:"status" dc:"api status"`
}
