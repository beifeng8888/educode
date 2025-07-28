package users

type Users struct {
}

func New() IUsers {
	return &Users{}
}
