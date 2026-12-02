package handlers

import "github.com/golang-jwt/jwt/v5"

type User struct {
	UserName string `json:"username"`
	Password string `json:"password"`
}

var Users = make(map[User]jwt.Token, 10)
