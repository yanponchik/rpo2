package repository

import (
	"database/sql"
	"time"

	"transport_card_api/models"
)

func (r *Repository) CreateTransaction(t *models.Transaction) error {
	created := t.Created_at
	if created.IsZero() {
		created = time.Now()
	}
	res, err := r.db.Exec(
		"INSERT INTO transactions (amount, card_id, terminal_id, created_at) VALUES (?, ?, ?, ?)",
		float64(t.Amount), t.Card_id, t.Terminal_id, created,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	t.ID = int(id)
	t.Created_at = created
	return nil
}

func (r *Repository) GetTransactionByID(id int) (*models.Transaction, error) {
	var t models.Transaction
	var amount float64
	err := r.db.QueryRow(
		"SELECT id, amount, card_id, terminal_id, created_at FROM transactions WHERE id = ?",
		id,
	).Scan(&t.ID, &amount, &t.Card_id, &t.Terminal_id, &t.Created_at)
	if err != nil {
		return nil, err
	}
	t.Amount = int(amount)
	return &t, nil
}

func (r *Repository) UpdateTransaction(t *models.Transaction) error {
	_, err := r.db.Exec(
		"UPDATE transactions SET amount = ?, card_id = ?, terminal_id = ?, created_at = ? WHERE id = ?",
		float64(t.Amount), t.Card_id, t.Terminal_id, t.Created_at, t.ID,
	)
	return err
}

func (r *Repository) DeleteTransaction(id int) error {
	_, err := r.db.Exec("DELETE FROM transactions WHERE id = ?", id)
	return err
}

func (r *Repository) ListTransactionsByUserID(userID int) ([]models.Transaction, error) {
	rows, err := r.db.Query(`
		SELECT t.id, t.amount, t.card_id, t.terminal_id, t.created_at
		FROM transactions t
		INNER JOIN cards c ON c.id = t.card_id
		WHERE c.user_id = ?
		ORDER BY t.created_at DESC, t.id DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTransactionRows(rows)
}

func scanTransactionRows(rows *sql.Rows) ([]models.Transaction, error) {
	var list []models.Transaction
	for rows.Next() {
		var t models.Transaction
		var amount float64
		if err := rows.Scan(&t.ID, &amount, &t.Card_id, &t.Terminal_id, &t.Created_at); err != nil {
			return nil, err
		}
		t.Amount = int(amount)
		list = append(list, t)
	}
	return list, rows.Err()
}

func (r *Repository) ListAllTransactions() ([]models.Transaction, error) {
	rows, err := r.db.Query(
		"SELECT id, amount, card_id, terminal_id, created_at FROM transactions ORDER BY created_at DESC, id DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTransactionRows(rows)
}
