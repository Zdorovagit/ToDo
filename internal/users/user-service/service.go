package users

import (
	"database/sql"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"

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
	var errsList []error

	switch {
	case len(username) < 1:
		errsList = append(errsList, errors.New("User must have a name"))
	case len(password) < 8:
	case !strings.ContainsAny(password, "123456789"):
		errsList = append(errsList, errors.New(`User must have a password longer than 8 characters
		and have numbers in it`))
	case len(email) < 1:
		errsList = append(errsList, errors.New("User must have an email"))
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	errsList = append(errsList, err)

	res, err := u.Repo.NewUser(username, string(hashedPassword), email)
	errsList = append(errsList, err)

	if errResult := errors.Join(errsList...); errResult != nil {
		return nil, errResult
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
