package handlers

type User struct {
	UserName string `json:"username"`
	Password string `json:"password"`
}

var Users = make(map[string]string, 10)
