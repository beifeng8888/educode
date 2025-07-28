package controller

import (
	"context"
	"educode/internal/consts"

	"github.com/gogf/gf/v2/frame/g"
)

func GetUserIdFromCtx(ctx context.Context) uint64 {
	return g.RequestFromCtx(ctx).Session.MustGet(consts.UserId).Uint64()
}
