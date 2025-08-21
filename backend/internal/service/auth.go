package service

import "context"

type IAuth interface {
	SetUserID(ctx context.Context, userID string) context.Context
	GetUserID(ctx context.Context) string
	CheckWorkspace(ctx context.Context, workspaceID string) (ok bool, err error)
}

var Auth IAuth

func RegisterAuth(i IAuth) {
	Auth = i
}
