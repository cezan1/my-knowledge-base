package user

import (
	"time"

	"knowledge-base/domain/shared"
)

type User struct {
	id           UserId
	email        Email
	passwordHash PasswordHash
	name         UserName
	createdAt    shared.DateTime
}

type UserData struct {
	ID           string
	Email        string
	PasswordHash string
	Name         string
	CreatedAt    string
}

func UserCreate(email Email, password Password, name UserName) (User, error) {
	passwordHash, err := PasswordHashFromPassword(password)
	if err != nil {
		return User{}, err
	}
	return User{
		id:           UserIdGenerate(),
		email:        email,
		passwordHash: passwordHash,
		name:         name,
		createdAt:    shared.DateTimeNow(),
	}, nil
}

func UserReconstitute(data UserData) (User, error) {
	email, err := EmailFromValue(data.Email)
	if err != nil {
		return User{}, err
	}
	name, err := UserNameFromValue(data.Name)
	if err != nil {
		return User{}, err
	}
	createdAt, err := shared.DateTimeFromString(data.CreatedAt)
	if err != nil {
		return User{}, err
	}
	return User{
		id:           UserIdFromValue(data.ID),
		email:        email,
		passwordHash: PasswordHashFromValue(data.PasswordHash),
		name:         name,
		createdAt:    createdAt,
	}, nil
}

func (u User) ID() UserId {
	return u.id
}

func (u User) Email() Email {
	return u.email
}

func (u User) Name() UserName {
	return u.name
}

func (u User) CreatedAt() shared.DateTime {
	return u.createdAt
}

func (u User) MatchesPassword(password Password) bool {
	return u.passwordHash.Matches(password)
}

func (u User) ToData() UserData {
	return UserData{
		ID:           u.id.Value(),
		Email:        u.email.Value(),
		PasswordHash: u.passwordHash.Value(),
		Name:         u.name.Value(),
		CreatedAt:    u.createdAt.String(),
	}
}

func (u User) UpdatedAt() time.Time {
	return time.Time{}
}
