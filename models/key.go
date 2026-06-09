package models

type Key struct {
	ID          int    `json:"id"`
	Key_value   string `json:"key_value"`
	Key_type    string `json:"key_type"`
	Sector      int    `json:"sector"`
	Description string `json:"description"`
}
