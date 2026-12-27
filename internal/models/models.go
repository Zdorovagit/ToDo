package models

import "github.com/golang-jwt/jwt/v5"

// Model for a user entity
type User struct {
	Id       int    `json:"id"`
	Name     string `json:"user-name"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

// Model for a task entity
type Task struct {
	Id   int    `json:"id"`
	Name string `json:"task-name"`
	Done bool   `json:"completed"`
}

// Claims model for Auth
type Claims struct {
	UserName string `json:"username"`
	jwt.RegisteredClaims
}

type ConetextClaims struct {
	CtxClaims string
}
