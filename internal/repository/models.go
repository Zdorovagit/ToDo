package repository

type User struct {
	Id       int    `json:"id"`
	Name     string `json:"user-name"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

type Task struct {
	Id   int    `json:"id"`
	Name string `json:"task-name"`
	Done bool   `json:"completed"`
}
