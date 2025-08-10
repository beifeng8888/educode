package users

import (
	"context"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/google/uuid"

	"educode/internal/dao"
	"educode/internal/model/do"
)

func (u *Users) Register(ctx context.Context, username, password string) (err error) {
	if err = checkUsername(ctx, username); err != nil {
		return
	}

	_, err = dao.Users.Ctx(ctx).Data(do.Users{
		Id:           uuid.NewString(),
		Username:     username,
		PasswordHash: gmd5.MustEncryptString(password),
	}).Insert()

	return
}

func checkUsername(ctx context.Context, username string) (err error) {
	count, err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Username, username).Count()
	if count > 0 {
		err = gerror.New("User already exists")
	}
	return
}
