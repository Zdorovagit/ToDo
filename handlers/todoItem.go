package handlers

type todoItem struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
	Done bool   `json:"isdone"`
}
