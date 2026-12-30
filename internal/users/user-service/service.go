package users

import (
	"database/sql"

	"github.com/Zdorovagit/ToDo/internal/models"
)

type TokenGenerator func(username string) (string, error)

type store interface {
	NewUser(name, password, email string) (sql.Result, error)
	TakeUser(email, password string) (*models.User, error)
}

type UserService struct {
	Repo     store
	TokenGen TokenGenerator
}

func (u *UserService) Register(username, password, email string) (sql.Result, error) {
	res, err := u.Repo.NewUser(username, password, email)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (u *UserService) LogIn(email, password string) (string, error) {
	user, err := u.Repo.TakeUser(email, password)
	if err != nil {
		return "", err
	}

	token, err := u.TokenGen(user.Name)
	if err != nil {
		return "", err
	}

	return token, nil
}
