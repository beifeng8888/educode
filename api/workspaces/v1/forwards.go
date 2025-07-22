package v1

import (
	"educode/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

type CreateForwardsReq struct {
	g.Meta        `path:"/:id/forwards" method:"post" tags:"Workspaces"`
	Id            uint64 `json:"id"`
	TargetService string `json:"targetService" orm:"target_service" description:""`
}

type CreateForwardsRes struct {
	Id uint64 `json:"id" dc:"forward id"`
}

type GetForwardsListReq struct {
	g.Meta `path:"/:id/forwards" method:"get" tags:"Workspaces"`
}

type GetForwardsListRes []entity.HttpForwards

type DeleteForwardsReq struct {
	g.Meta `path:"/:wid/forwards/:id" method:"delete" tags:"Workspaces"`
	Wid    uint64 `json:"wid"`
	Id     uint64 `json:"id"`
}

type DeleteForwardsRes struct {
}
