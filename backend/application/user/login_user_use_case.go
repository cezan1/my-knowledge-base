package user

import (
	"knowledge-base/domain/shared"
	"knowledge-base/domain/user"
)

type LoginUserCommand struct {
	Email    string
	Password string
}

type LoginUserResult struct {
	Token  string
	UserID string
	Email  string
	Name   string
	Avatar string
}

type LoginUserUseCase struct {
	userRepository UserRepository
	tokenGenerator TokenGenerator
}

func NewLoginUserUseCase(userRepository UserRepository, tokenGenerator TokenGenerator) *LoginUserUseCase {
	return &LoginUserUseCase{
		userRepository: userRepository,
		tokenGenerator: tokenGenerator,
	}
}

func (uc *LoginUserUseCase) Execute(cmd LoginUserCommand) (shared.Result[LoginUserResult, user.UserError], error) {
	email, err := user.EmailFromValue(cmd.Email)
	if err != nil {
		return shared.Err[LoginUserResult, user.UserError](&user.InvalidCredentialsError{}), nil
	}

	password, err := user.PasswordFromValue(cmd.Password)
	if err != nil {
		return shared.Err[LoginUserResult, user.UserError](&user.InvalidCredentialsError{}), nil
	}

	foundUser, err := uc.userRepository.FindByEmail(email)
	if err != nil {
		return shared.Err[LoginUserResult, user.UserError](&user.UserNotFoundError{}), err
	}

	if foundUser == nil {
		return shared.Err[LoginUserResult, user.UserError](&user.InvalidCredentialsError{}), nil
	}

	if !foundUser.MatchesPassword(password) {
		return shared.Err[LoginUserResult, user.UserError](&user.InvalidCredentialsError{}), nil
	}

	token, err := uc.tokenGenerator.Generate(foundUser.ID())
	if err != nil {
		return shared.Err[LoginUserResult, user.UserError](&user.InvalidCredentialsError{}), err
	}

	var avatar string
	if foundUser.AvatarPath() != nil {
		avatar = *foundUser.AvatarPath()
	}

	return shared.Ok[LoginUserResult, user.UserError](LoginUserResult{
		Token:  token,
		UserID: foundUser.ID().Value(),
		Email:  foundUser.Email().Value(),
		Name:   foundUser.Name().Value(),
		Avatar: avatar,
	}), nil
}
