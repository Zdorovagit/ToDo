package handlers

type change struct {
	Name string `json:"name"`
	Done bool   `json:"isdone"`
}
