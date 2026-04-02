package repository

import (
	"strconv"

	"transport_card_api/models"
)

func (r *Repository) CreateTerminal(t *models.Terminal) error {
	sn := strconv.Itoa(t.Serial_number)
	res, err := r.db.Exec(
		"INSERT INTO terminals (serial_number, address, name) VALUES (?, ?, ?)",
		sn, t.Address, t.Name,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	t.ID = int(id)
	return nil
}

func (r *Repository) GetTerminalByID(id int) (*models.Terminal, error) {
	var t models.Terminal
	var sn string
	err := r.db.QueryRow(
		"SELECT id, serial_number, address, name FROM terminals WHERE id = ?",
		id,
	).Scan(&t.ID, &sn, &t.Address, &t.Name)
	if err != nil {
		return nil, err
	}
	t.Serial_number, _ = strconv.Atoi(sn)
	return &t, nil
}

func (r *Repository) UpdateTerminal(t *models.Terminal) error {
	sn := strconv.Itoa(t.Serial_number)
	_, err := r.db.Exec(
		"UPDATE terminals SET serial_number = ?, address = ?, name = ? WHERE id = ?",
		sn, t.Address, t.Name, t.ID,
	)
	return err
}

func (r *Repository) DeleteTerminal(id int) error {
	_, err := r.db.Exec("DELETE FROM terminals WHERE id = ?", id)
	return err
}

func (r *Repository) ListAllTerminals() ([]models.Terminal, error) {
	rows, err := r.db.Query("SELECT id, serial_number, address, name FROM terminals ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Terminal
	for rows.Next() {
		var t models.Terminal
		var sn string
		if err := rows.Scan(&t.ID, &sn, &t.Address, &t.Name); err != nil {
			return nil, err
		}
		t.Serial_number, _ = strconv.Atoi(sn)
		list = append(list, t)
	}
	return list, rows.Err()
}
