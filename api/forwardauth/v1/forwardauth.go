package v1

import "github.com/gogf/gf/v2/frame/g"

type ForwardauthReq struct {
	g.Meta `path:"/:id/:port/*" method:"all" tags:"Forwardauth" summary:"/:id/:port/*" dc:"auth api for envoy"`
	Id     uint64 `v:"required" in:"path"`
	Port   uint16 `v:"required" in:"path"`
}

type ForwardauthRes struct {
}
