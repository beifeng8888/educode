package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type LoginReq struct {
	g.Meta   `path:"/login" tags:"Users" method:"post" summary:"Login"`
	Username string `v:"required" json:"username"`
	Password string `v:"required" json:"password"`
}
type LoginRes struct {
}
