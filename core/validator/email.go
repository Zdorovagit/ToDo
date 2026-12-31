package validator

import (
	"net/mail"
	"strings"

	errCore "github.com/Zdorovagit/ToDo/core/errors"
)

func EmailValidator(email string) (bool, error) {
	email = strings.TrimSpace(email)

	if email == "" {
		return false, errCore.ErrInvalidEmail
	}

	address, specvalid := mail.ParseAddress(email)
	if specvalid != nil {
		return false, specvalid
	}

	if address.Address != email {
		return false, errCore.ErrInvalidEmail
	}
	at := strings.LastIndex(address.Address, "@")
	if at <= 0 || at == len(address.Address)-1 {
		return false, errCore.ErrInvalidEmail
	}

	domain := address.Address[at+1:]
	if domain == "" || len(domain) < 1 {
		return false, errCore.ErrInvalidEmail
	}

	ending := strings.LastIndex(domain, "@")
	if ending <= 0 || ending == len(address.Address)-1 {
		return false, errCore.ErrInvalidEmail
	}
	return true, nil
}
