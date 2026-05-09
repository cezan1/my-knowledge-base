package user

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidPassword = errors.New("password must be at least 6 characters")

type Password struct {
	value string
}

func PasswordFromValue(value string) (Password, error) {
	if len(value) < 6 {
		return Password{}, ErrInvalidPassword
	}
	return Password{value: value}, nil
}

func (p Password) Value() string {
	return p.value
}

type PasswordHash struct {
	value string
}

func PasswordHashFromPassword(password Password) (PasswordHash, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password.value), bcrypt.DefaultCost)
	if err != nil {
		return PasswordHash{}, err
	}
	return PasswordHash{value: string(hash)}, nil
}

func PasswordHashFromValue(value string) PasswordHash {
	return PasswordHash{value: value}
}

func (h PasswordHash) Value() string {
	return h.value
}

func (h PasswordHash) Matches(password Password) bool {
	err := bcrypt.CompareHashAndPassword([]byte(h.value), []byte(password.value))
	return err == nil
}
