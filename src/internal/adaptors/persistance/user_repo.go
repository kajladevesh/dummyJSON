package persistance

import (
	"dummyjson/src/internal/core/errors"
	"dummyjson/src/internal/core/session"

	"fmt"
)

type UserRepo struct {
	db *Database
}

func NewUserRepo(d *Database) UserRepo {
	return UserRepo{db: d}
}

func (u *UserRepo) StoreUser(user session.LoginResponse) error {

	// Check if user with the same email already exists
	var count int
	err := u.db.db.QueryRow(`
		SELECT COUNT(*) FROM "users" WHERE email = $1 OR username = $2
	`, user.Email, user.Username).Scan(&count)
	if err != nil {
		return fmt.Errorf("%w: database error during user existence check", errors.ErrInternalServer)

	}

	if count > 0 {
		return errors.ErrUserAlreadyExists
	}

	_, err = u.db.db.Exec(`
	INSERT INTO "users" 
	(username, email, first_name, last_name, gender, access_token, refresh_token) 
	VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		user.Username, user.Email, user.FirstName, user.LastName, user.Gender, user.AccessToken, user.RefreshToken,
	)

	if err != nil {
		return fmt.Errorf("%w: failed inserting user", errors.ErrInternalServer)

	}
	return nil
}
