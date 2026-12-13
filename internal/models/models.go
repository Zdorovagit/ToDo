package models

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
