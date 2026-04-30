package user

import (
	"knowledge-base/domain/user"
)

type UserRepository interface {
	Save(user user.User) error
	Update(user user.User) error
	FindByID(id user.UserId) (*user.User, error)
	FindByEmail(email user.Email) (*user.User, error)
}

type TokenGenerator interface {
	Generate(userID user.UserId) (string, error)
}
