package persistence

import (
	"database/sql"

	"knowledge-base/domain/user"
)

type UserRepositoryImpl struct {
	db *sql.DB
}

func NewUserRepositoryImpl(db *sql.DB) *UserRepositoryImpl {
	return &UserRepositoryImpl{db: db}
}

func (r *UserRepositoryImpl) Save(u user.User) error {
	_, err := r.db.Exec(
		`INSERT INTO users (id, email, password_hash, name, avatar_path, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		u.ID().Value(),
		u.Email().Value(),
		u.ToData().PasswordHash,
		u.Name().Value(),
		u.AvatarPath(),
		u.CreatedAt().String(),
	)
	return err
}

func (r *UserRepositoryImpl) Update(u user.User) error {
	_, err := r.db.Exec(
		`UPDATE users SET name = ?, avatar_path = ? WHERE id = ?`,
		u.Name().Value(),
		u.AvatarPath(),
		u.ID().Value(),
	)
	return err
}

func (r *UserRepositoryImpl) FindByID(id user.UserId) (*user.User, error) {
	row := r.db.QueryRow(`SELECT id, email, password_hash, name, avatar_path, created_at FROM users WHERE id = ?`, id.Value())
	return r.scanUser(row)
}

func (r *UserRepositoryImpl) FindByEmail(email user.Email) (*user.User, error) {
	row := r.db.QueryRow(`SELECT id, email, password_hash, name, avatar_path, created_at FROM users WHERE email = ?`, email.Value())
	return r.scanUser(row)
}

func (r *UserRepositoryImpl) scanUser(row *sql.Row) (*user.User, error) {
	var data user.UserData
	err := row.Scan(
		&data.ID,
		&data.Email,
		&data.PasswordHash,
		&data.Name,
		&data.AvatarPath,
		&data.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u, err := user.UserReconstitute(data)
	if err != nil {
		return nil, err
	}
	return &u, nil
}
