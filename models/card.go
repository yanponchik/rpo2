package models

type Card struct {
	ID          int    `json:"id"`
	Card_number string `json:"card_number"`
	Balance     int    `json:"balance"`
	Blocked     bool   `json:"blocked"`
	Owner_name  string `json:"owner_name"`
	Key_id      int    `json:"key_id"`
	User_id     int    `json:"user_id"` // владелец карты; участник видит только свои
}
