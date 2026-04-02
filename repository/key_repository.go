package repository

import (
	"transport_card_api/models"
)

func (r *Repository) CreateKey(k *models.Key) error {
	res, err := r.db.Exec(
		"INSERT INTO keys (key_value) VALUES (?)",
		k.Key_value,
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
	rows, err := r.db.Query("SELECT id, key_value FROM keys ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []models.Key
	for rows.Next() {
		var k models.Key
		if err := rows.Scan(&k.ID, &k.Key_value); err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, rows.Err()
}

func (r *Repository) GetKeyByID(id int) (*models.Key, error) {
	var k models.Key
	err := r.db.QueryRow(
		"SELECT id, key_value FROM keys WHERE id = ?",
		id,
	).Scan(&k.ID, &k.Key_value)
	if err != nil {
		return nil, err
	}
	return &k, nil
}

func (r *Repository) UpdateKey(k *models.Key) error {
	_, err := r.db.Exec(
		"UPDATE keys SET key_value = ? WHERE id = ?",
		k.Key_value, k.ID,
	)
	return err
}

func (r *Repository) DeleteKey(id int) error {
	_, err := r.db.Exec("DELETE FROM keys WHERE id = ?", id)
	return err
}
