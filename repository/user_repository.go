package repository

import (
	"database/sql"

	"transport_card_api/models"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetUserByID(id int) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow(
		"SELECT id, login, password, is_admin FROM users WHERE id = ?",
		id,
	).Scan(&u.ID, &u.Login, &u.Password, &u.IsAdmin)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) GetUserByLogin(login string) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow(
		"SELECT id, login, password, is_admin FROM users WHERE login = ?",
		login,
	).Scan(&u.ID, &u.Login, &u.Password, &u.IsAdmin)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) CreateUser(u *models.User) error {
	res, err := r.db.Exec(
		"INSERT INTO users (login, password, is_admin) VALUES (?, ?, ?)",
		u.Login, u.Password, u.IsAdmin,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	u.ID = int(id)
	return nil
}

func (r *Repository) UpdateUser(u *models.User) error {
	_, err := r.db.Exec(
		"UPDATE users SET login = ?, password = ?, is_admin = ? WHERE id = ?",
		u.Login, u.Password, u.IsAdmin, u.ID,
	)
	return err
}

func (r *Repository) DeleteUser(id int) error {
	_, err := r.db.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}

func (r *Repository) ListAllUsers() ([]models.User, error) {
	rows, err := r.db.Query("SELECT id, login, password, is_admin FROM users ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Login, &u.Password, &u.IsAdmin); err != nil {
			return nil, err
		}
		list = append(list, u)
	}
	return list, rows.Err()
}
