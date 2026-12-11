package auth

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrKeyNotFound  = errors.New("Key was not found")
	ErrInvalidToken = errors.New("Invalid Token")
)

type Claims struct {
	UserName string `json:"username"`
	jwt.RegisteredClaims
}

func validSign() ([]byte, error) {
	var secret = os.Getenv("JWT_SECRET")

	if secret == "" {
		return nil, ErrKeyNotFound
	}

	return []byte(secret), nil
}

func Creation(username string) (string, error) {
	var now = time.Now()

	var claims = Claims{
		UserName: username,

		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
		},
	}

	key, err := validSign()
	if err != nil {
		return "", err
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(key)
	if err != nil {
		return "", err
	}

	return signedToken, nil
}

func AuthRequired(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")

		if !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")

		if err := Parser(token); err != nil {
			if errors.Is(err, jwt.ErrTokenExpired) {
				http.Error(w, "Your token is expired, please refresh", http.StatusUnauthorized)
				return
			}
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		next(w, r)

	}
}

func Parser(token string) error {
	claims := &Claims{}
	parsedToken, err := jwt.ParseWithClaims(token, claims,
		func(key *jwt.Token) (any, error) {
			if key.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("Unfamiliar signing method %v", key.Method)
			}

			return validSign()
		}, jwt.WithExpirationRequired(), jwt.WithValidMethods([]string{"HS256"}))

	if err != nil {
		return err
	}

	if !parsedToken.Valid {
		return ErrInvalidToken
	}
	if claims.UserName == "" {
		return ErrInvalidToken
	}

	return nil
}
