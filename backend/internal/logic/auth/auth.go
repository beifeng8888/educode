package auth

import (
	"context"
	"educode/internal/consts"
	"educode/internal/dao"
	"educode/internal/service"
)

type sAuth struct{}

func init() {
	service.RegisterAuth(&sAuth{})
}

func (a *sAuth) SetUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, consts.KeyUserID, userID)
}

func (a *sAuth) GetUserID(ctx context.Context) string {
	return ctx.Value(consts.KeyUserID).(string)
}

func (a *sAuth) CheckWorkspace(ctx context.Context, workspaceID string) (ok bool, err error) {
	w, err := dao.Workspaces.GetOne(ctx, workspaceID)
	if err != nil {
		return false, err
	}
	if w != nil {
		return w.UserId == a.GetUserID(ctx), nil
	}
	return false, nil
}
