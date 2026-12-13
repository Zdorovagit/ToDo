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

// A set of required data for generating a valid token
type Claims struct {
	UserName string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
	jwt.RegisteredClaims
}

// Function that checks the .env file and returns a key.
//
// # Returns a key if all went smoothly
//
// Otherwise returns an error if key is not found.
func validSign() ([]byte, error) {
	var secret = os.Getenv("JWT_SECRET")

	if secret == "" {
		return nil, ErrKeyNotFound
	}

	return []byte(secret), nil
}

// Function that creates a token.
//
// First it takes time it started and specifies all needed Claims.
// Then procceeds to take a key throug validSign() function.
// After function created a token and signs it and checks for errors.
func TokenGenerator(username, email, password string) (string, error) {
	var now = time.Now()

	var claims = Claims{
		UserName: username,
		Email:    email,
		Password: password,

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

// Function provides a simple, straight forward parsing mechanism for token.
//
// It checks for token to have a proper crypting method, valid expiration date and for claims` throughness.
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
	if claims.UserName == "" || claims.Email == "" || claims.Password == "" {
		return ErrInvalidToken
	}

	return nil
}

// Middleware function that checks request header.
//
// First, we check for the right prefix so we are sure it is a token.
// Second, we parse a token and check it for errors, making empthasy on expiration, just for control,
// if errors occure we return and ErrInvalidKey and unathorized status.
// Should return a function passed to it with all reqiured HandlerFunc staff.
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
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		next(w, r)

	}
}
