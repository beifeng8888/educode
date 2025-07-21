package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type WhoamiReq struct {
	g.Meta   `path:"/whoami" tags:"Users" method:"get" summary:"get my username"`
}
type WhoamiRes struct {
	Username string `json:"username"`
}
