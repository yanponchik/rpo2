package repository

import (
	"strings"
	"transport_card_api/models"
)

func (r *Repository) CreateKey(k *models.Key) error {
	normalizeKey(k)
	res, err := r.db.Exec(
		"INSERT INTO keys (key_value, key_type, sector, description) VALUES (?, ?, ?, ?)",
		k.Key_value, k.Key_type, k.Sector, k.Description,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	k.ID = int(id)
	return nil
}

func (r *Repository) GetAllKeys() ([]models.Key, error) {
	rows, err := r.db.Query("SELECT id, key_value, key_type, sector, description FROM keys ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []models.Key
	for rows.Next() {
		var k models.Key
		if err := rows.Scan(&k.ID, &k.Key_value, &k.Key_type, &k.Sector, &k.Description); err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, rows.Err()
}

func (r *Repository) GetKeyByID(id int) (*models.Key, error) {
	var k models.Key
	err := r.db.QueryRow(
		"SELECT id, key_value, key_type, sector, description FROM keys WHERE id = ?",
		id,
	).Scan(&k.ID, &k.Key_value, &k.Key_type, &k.Sector, &k.Description)
	if err != nil {
		return nil, err
	}
	return &k, nil
}

func (r *Repository) UpdateKey(k *models.Key) error {
	normalizeKey(k)
	_, err := r.db.Exec(
		"UPDATE keys SET key_value = ?, key_type = ?, sector = ?, description = ? WHERE id = ?",
		k.Key_value, k.Key_type, k.Sector, k.Description, k.ID,
	)
	return err
}

func (r *Repository) DeleteKey(id int) error {
	_, err := r.db.Exec("DELETE FROM keys WHERE id = ?", id)
	return err
}

func normalizeKey(k *models.Key) {
	k.Key_value = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(k.Key_value), " ", ""))
	k.Key_type = strings.ToUpper(strings.TrimSpace(k.Key_type))
	if k.Key_type == "" {
		k.Key_type = "B"
	}
	if k.Sector <= 0 {
		k.Sector = 1
	}
}
