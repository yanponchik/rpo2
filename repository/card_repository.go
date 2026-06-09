package repository

import (
	"database/sql"
	"strings"

	"transport_card_api/models"
)

// CardRepository — доступ к картам для платёжных сценариев.
type CardRepository interface {
	GetByNumber(cardNumber string) (*models.Card, error)
}

func scanCardUserID(uid sql.NullInt64) int {
	if uid.Valid {
		return int(uid.Int64)
	}
	return 0
}

func normalizeCardNumber(cardNumber string) string {
	normalized := strings.TrimSpace(strings.ToUpper(cardNumber))
	normalized = strings.ReplaceAll(normalized, " ", "")
	normalized = strings.ReplaceAll(normalized, ":", "")
	normalized = strings.ReplaceAll(normalized, "-", "")
	return normalized
}

func (r *Repository) CreateCard(c *models.Card) error {
	c.Card_number = normalizeCardNumber(c.Card_number)
	var ownerID interface{}
	if c.User_id > 0 {
		ownerID = c.User_id
	}
	res, err := r.db.Exec(
		"INSERT INTO cards (card_number, balance, blocked, owner_name, key_id, user_id) VALUES (?, ?, ?, ?, ?, ?)",
		c.Card_number, float64(c.Balance), c.Blocked, c.Owner_name, c.Key_id, ownerID,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	c.ID = int(id)
	return nil
}

// GetByNumber реализует CardRepository.
func (r *Repository) GetByNumber(cardNumber string) (*models.Card, error) {
	var c models.Card
	var balance float64
	var uid sql.NullInt64
	err := r.db.QueryRow(
		"SELECT id, card_number, balance, blocked, owner_name, key_id, user_id FROM cards WHERE card_number = ?",
		normalizeCardNumber(cardNumber),
	).Scan(&c.ID, &c.Card_number, &balance, &c.Blocked, &c.Owner_name, &c.Key_id, &uid)
	if err != nil {
		return nil, err
	}
	c.Balance = int(balance)
	c.User_id = scanCardUserID(uid)
	return &c, nil
}

func (r *Repository) GetCardByID(id int) (*models.Card, error) {
	var c models.Card
	var balance float64
	var uid sql.NullInt64
	err := r.db.QueryRow(
		"SELECT id, card_number, balance, blocked, owner_name, key_id, user_id FROM cards WHERE id = ?",
		id,
	).Scan(&c.ID, &c.Card_number, &balance, &c.Blocked, &c.Owner_name, &c.Key_id, &uid)
	if err != nil {
		return nil, err
	}
	c.Balance = int(balance)
	c.User_id = scanCardUserID(uid)
	return &c, nil
}

// CardBelongsToUser true, если карта существует и привязана к userID.
func (r *Repository) CardBelongsToUser(cardID, userID int) (bool, error) {
	var n int
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM cards WHERE id = ? AND user_id = ?",
		cardID, userID,
	).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (r *Repository) UpdateCard(c *models.Card) error {
	c.Card_number = normalizeCardNumber(c.Card_number)
	var ownerID interface{}
	if c.User_id > 0 {
		ownerID = c.User_id
	} else {
		ownerID = nil
	}
	_, err := r.db.Exec(
		"UPDATE cards SET card_number = ?, balance = ?, blocked = ?, owner_name = ?, key_id = ?, user_id = ? WHERE id = ?",
		c.Card_number, float64(c.Balance), c.Blocked, c.Owner_name, c.Key_id, ownerID, c.ID,
	)
	return err
}

func (r *Repository) DeleteCard(id int) error {
	_, err := r.db.Exec("DELETE FROM cards WHERE id = ?", id)
	return err
}

func (r *Repository) UpdateCardBalance(id int, balance int) error {
	_, err := r.db.Exec("UPDATE cards SET balance = ? WHERE id = ?", float64(balance), id)
	return err
}

func (r *Repository) ListAllCards() ([]models.Card, error) {
	rows, err := r.db.Query("SELECT id, card_number, balance, blocked, owner_name, key_id, user_id FROM cards ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Card
	for rows.Next() {
		var c models.Card
		var bal float64
		var uid sql.NullInt64
		if err := rows.Scan(&c.ID, &c.Card_number, &bal, &c.Blocked, &c.Owner_name, &c.Key_id, &uid); err != nil {
			return nil, err
		}
		c.Balance = int(bal)
		c.User_id = scanCardUserID(uid)
		list = append(list, c)
	}
	return list, rows.Err()
}

func (r *Repository) ListCardsByUserID(userID int) ([]models.Card, error) {
	rows, err := r.db.Query(
		"SELECT id, card_number, balance, blocked, owner_name, key_id, user_id FROM cards WHERE user_id = ? ORDER BY id",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Card
	for rows.Next() {
		var c models.Card
		var bal float64
		var uid sql.NullInt64
		if err := rows.Scan(&c.ID, &c.Card_number, &bal, &c.Blocked, &c.Owner_name, &c.Key_id, &uid); err != nil {
			return nil, err
		}
		c.Balance = int(bal)
		c.User_id = scanCardUserID(uid)
		list = append(list, c)
	}
	return list, rows.Err()
}
