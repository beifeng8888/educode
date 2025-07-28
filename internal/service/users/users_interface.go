package users

import (
	"context"
)

type IUsers interface {
	Login(ctx context.Context, username, password string) (userId uint64, err error)
	Register(ctx context.Context, username, password string) (err error)
	GetUsername(ctx context.Context, userId uint64) (username string, err error)
}
