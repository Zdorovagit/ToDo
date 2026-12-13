package repository

import (
	"database/sql"
	"errors"

	"github.com/Zdorovagit/ToDo/Internal/models"
)

func (r *Repo) NewUser(name, password, email string) (sql.Result, error) {
	res, err := r.db.Exec(
		`INSERT INTO users (name, password, email) 
		VALUES ($1, $2, $3) 
		ON CONFLICT (email) 
		DO NOTHING`, name, password, email)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rowsAffected == 0 {
		return nil, errors.New("user with this email already exists")
	}
	return res, nil
}

func (r *Repo) LogIn(email, password string) (*models.User, error) {
	var user = &models.User{}

	row := r.db.QueryRow("SELECT id, user_name, email, password FROM users WHERE email = $1 AND password = $2",
		email, password)
	if err := row.Scan(&user.Id,
		&user.Name,
		&user.Email,
		&user.Password); err != nil {
		return nil, err
	}
	return user, nil
}
