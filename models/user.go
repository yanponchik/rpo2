package models

type User struct {
	ID       int    `json:"id"`
	Login    string `json:"login"`
	Password string `json:"-"`
	IsAdmin  bool   `json:"is_admin"`
}
