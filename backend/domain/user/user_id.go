package user

import (
	"github.com/google/uuid"
)

type UserId struct {
	value string
}

func UserIdGenerate() UserId {
	return UserId{value: uuid.New().String()}
}

func UserIdFromValue(value string) UserId {
	return UserId{value: value}
}

func (id UserId) Value() string {
	return id.value
}

func (id UserId) String() string {
	return id.value
}

func (id UserId) Equals(other UserId) bool {
	return id.value == other.value
}
