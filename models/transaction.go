package models

import "time"

type Transaction struct {
	ID          int       `json:"id"`
	Amount      int       `json:"amount"`
	Card_id     int       `json:"card_id"`
	Terminal_id int       `json:"terminal_id"`
	Created_at  time.Time `json:"created_at"`
}
