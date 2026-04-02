package models

type Card struct {
	ID          int    `json:"id"`
	Card_number int    `json:"card_number"`
	Balance     int    `json:"balance"`
	Blocked     bool   `json:"blocked"`
	Owner_name  string `json:"owner_name"`
	Key_id      int    `json:"key_id"`
}
