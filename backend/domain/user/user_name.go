package user

import (
	"errors"
)

var ErrInvalidUserName = errors.New("user name cannot be empty")

type UserName struct {
	value string
}

func UserNameFromValue(value string) (UserName, error) {
	if value == "" {
		return UserName{}, ErrInvalidUserName
	}
	return UserName{value: value}, nil
}

func (n UserName) Value() string {
	return n.value
}

func (n UserName) String() string {
	return n.value
}
