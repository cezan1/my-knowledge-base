package user

import (
	"knowledge-base/domain/shared"
	"knowledge-base/domain/user"
)

type RegisterUserCommand struct {
	Email    string
	Password string
	Name     string
}

type RegisterUserResult struct {
	UserID string
	Email  string
	Name   string
}

type RegisterUserUseCase struct {
	userRepository  UserRepository
	eventPublisher shared.DomainEventPublisher
}

func NewRegisterUserUseCase(userRepository UserRepository, eventPublisher shared.DomainEventPublisher) *RegisterUserUseCase {
	return &RegisterUserUseCase{
		userRepository:  userRepository,
		eventPublisher: eventPublisher,
	}
}

func (uc *RegisterUserUseCase) Execute(cmd RegisterUserCommand) (shared.Result[RegisterUserResult, user.UserError], error) {
	email, err := user.EmailFromValue(cmd.Email)
	if err != nil {
		return shared.Err[RegisterUserResult, user.UserError](&user.InvalidCredentialsError{}), nil
	}

	password, err := user.PasswordFromValue(cmd.Password)
	if err != nil {
		return shared.Err[RegisterUserResult, user.UserError](&user.InvalidCredentialsError{}), nil
	}

	name, err := user.UserNameFromValue(cmd.Name)
	if err != nil {
		return shared.Err[RegisterUserResult, user.UserError](&user.InvalidCredentialsError{}), nil
	}

	existingUser, err := uc.userRepository.FindByEmail(email)
	if err != nil {
		return shared.Err[RegisterUserResult, user.UserError](&user.UserNotFoundError{}), err
	}

	if existingUser != nil {
		return shared.Err[RegisterUserResult, user.UserError](&user.EmailAlreadyExistsError{Email: email}), nil
	}

	newUser, err := user.UserCreate(email, password, name)
	if err != nil {
		return shared.Err[RegisterUserResult, user.UserError](&user.InvalidCredentialsError{}), err
	}

	err = uc.userRepository.Save(newUser)
	if err != nil {
		return shared.Err[RegisterUserResult, user.UserError](&user.UserNotFoundError{}), err
	}

	return shared.Ok[RegisterUserResult, user.UserError](RegisterUserResult{
		UserID: newUser.ID().Value(),
		Email:  newUser.Email().Value(),
		Name:   newUser.Name().Value(),
	}), nil
}
