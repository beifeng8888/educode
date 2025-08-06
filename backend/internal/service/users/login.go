package users

import (
	"context"
	"educode/internal/dao"
	"educode/internal/model/do"
	"educode/internal/model/entity"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
)

func (u *Users) Login(ctx context.Context, username, password string) (userId string, err error) {
	var user *entity.Users

	err = dao.Users.Ctx(ctx).Where(dao.Users.Columns().Username, username).Scan(&user)
	if err != nil {
	} else if user == nil {
		err = gerror.NewCode(gcode.CodeValidationFailed, "Account or password incorrect")
	} else if user.PasswordHash != gmd5.MustEncryptString(password) {
		err = gerror.NewCode(gcode.CodeValidationFailed, "Account or password incorrect")
	} else {
		userId = user.Id
		_, _ = dao.Users.Ctx(ctx).Where(dao.Users.Columns().Username, username).Update(do.Users{LastLoginAt: gtime.Now()})
	}
	return
}
