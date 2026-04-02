package models

type Terminal struct {
	ID            int    `json:"id"`
	Serial_number int    `json:"serial_number"`
	Address       string `json:"address"`
	Name          string `json:"name"`
}
