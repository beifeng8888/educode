package users

import (
	"context"
	"educode/internal/dao"
	"educode/internal/model/do"
)

func (u *Users) GetUsername(ctx context.Context, userId string) (username string, err error) {
	var user struct {
		Username string
	}

	err = dao.Users.Ctx(ctx).Where(do.Users{Id: userId}).Scan(&user)
	username = user.Username
	return
}
