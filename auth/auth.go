package auth

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserName string `json:"username"`
	jwt.RegisteredClaims
}

func validSign() ([]byte, error) {
	var secret = os.Getenv("JWT_SECRET")

	if secret == "" {
		return nil, errors.New("JWT_SECRET is not found")
	}

	return []byte(secret), nil
}

func creation(username string) (string, error) {
	var start = time.Now()
	var expiration = time.Now().Add(15 * time.Minute)
	key, err := validSign()
	if err != nil {
		return "", nil
	}

	var claims = Claims{
		UserName:  username,
		IssuedAt:  jwt.NewNumericDate(start),
		ExpiresAt: jwt.NewNumericDate(expiration),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(key)

	if err != nil {
		return "", nil
	}

	return signedToken, nil
}
