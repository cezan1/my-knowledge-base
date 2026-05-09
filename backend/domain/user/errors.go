package user

import "fmt"

type UserError interface {
	error
	ErrorType() string
}

type EmailAlreadyExistsError struct {
	Email Email
}

func (e *EmailAlreadyExistsError) Error() string {
	return fmt.Sprintf("email already exists: %s", e.Email.Value())
}

func (e *EmailAlreadyExistsError) ErrorType() string {
	return "EmailAlreadyExistsError"
}

type InvalidCredentialsError struct{}

func (e *InvalidCredentialsError) Error() string {
	return "invalid email or password"
}

func (e *InvalidCredentialsError) ErrorType() string {
	return "InvalidCredentialsError"
}

type UserNotFoundError struct {
	UserID UserId
}

func (e *UserNotFoundError) Error() string {
	return fmt.Sprintf("user not found: %s", e.UserID.Value())
}

func (e *UserNotFoundError) ErrorType() string {
	return "UserNotFoundError"
}
