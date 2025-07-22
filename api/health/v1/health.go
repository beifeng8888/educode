package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type HealthReq struct {
	g.Meta `path:"/" method:"get" tags:"Health"`
}
type HealthRes struct {
	Status string `json:"status" dc:"api status, OK if server is ok"`
}
