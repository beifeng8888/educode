package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type RegisterReq struct {
	g.Meta   `path:"/register" tags:"Users" method:"post" summary:"Register"`
	Username string `v:"required" json:"username"`
	Password string `v:"required" json:"password"`
}
type RegisterRes struct {
}
