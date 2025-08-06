package users

import (
	"context"
)

type IUsers interface {
	Login(ctx context.Context, username, password string) (userId string, err error)
	Register(ctx context.Context, username, password string) (err error)
	GetUsername(ctx context.Context, userId string) (username string, err error)
}
