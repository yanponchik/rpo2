package repository

import (
	"strconv"

	"transport_card_api/models"
)

// CardRepository — доступ к картам для платёжных сценариев.
type CardRepository interface {
	GetByNumber(cardNumber string) (*models.Card, error)
}

func (r *Repository) CreateCard(c *models.Card) error {
	cardNumber := strconv.Itoa(c.Card_number)
	res, err := r.db.Exec(
		"INSERT INTO cards (card_number, balance, blocked, owner_name, key_id) VALUES (?, ?, ?, ?, ?)",
		cardNumber, float64(c.Balance), c.Blocked, c.Owner_name, c.Key_id,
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
	var cardNumberDB string
	var balance float64
	err := r.db.QueryRow(
		"SELECT id, card_number, balance, blocked, owner_name, key_id FROM cards WHERE card_number = ?",
		cardNumber,
	).Scan(&c.ID, &cardNumberDB, &balance, &c.Blocked, &c.Owner_name, &c.Key_id)
	if err != nil {
		return nil, err
	}
	c.Card_number, _ = strconv.Atoi(cardNumberDB)
	c.Balance = int(balance)
	return &c, nil
}

func (r *Repository) GetCardByID(id int) (*models.Card, error) {
	var c models.Card
	var cardNumber string
	var balance float64
	err := r.db.QueryRow(
		"SELECT id, card_number, balance, blocked, owner_name, key_id FROM cards WHERE id = ?",
		id,
	).Scan(&c.ID, &cardNumber, &balance, &c.Blocked, &c.Owner_name, &c.Key_id)
	if err != nil {
		return nil, err
	}
	c.Card_number, _ = strconv.Atoi(cardNumber)
	c.Balance = int(balance)
	return &c, nil
}

func (r *Repository) UpdateCard(c *models.Card) error {
	cardNumber := strconv.Itoa(c.Card_number)
	_, err := r.db.Exec(
		"UPDATE cards SET card_number = ?, balance = ?, blocked = ?, owner_name = ?, key_id = ? WHERE id = ?",
		cardNumber, float64(c.Balance), c.Blocked, c.Owner_name, c.Key_id, c.ID,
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
	rows, err := r.db.Query("SELECT id, card_number, balance, blocked, owner_name, key_id FROM cards ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Card
	for rows.Next() {
		var c models.Card
		var cardNumber string
		var bal float64
		if err := rows.Scan(&c.ID, &cardNumber, &bal, &c.Blocked, &c.Owner_name, &c.Key_id); err != nil {
			return nil, err
		}
		c.Card_number, _ = strconv.Atoi(cardNumber)
		c.Balance = int(bal)
		list = append(list, c)
	}
	return list, rows.Err()
}
