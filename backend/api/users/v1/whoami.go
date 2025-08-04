package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type WhoamiReq struct {
	g.Meta `path:"/whoami" method:"get" tags:"Users"`
}

type WhoamiRes struct {
	Username string `json:"username"`
}
