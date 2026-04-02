package database

import (
	"database/sql"
	_ "embed"
)

//go:embed bootstrap_schema.sql
var bootstrapSchemaSQL string

//go:embed bootstrap_seed.sql
var bootstrapSeedSQL string

// ApplyBootstrap создаёт таблицы при необходимости и один раз заполняет демо-данные, если users пуста.
func ApplyBootstrap(db *sql.DB) error {
	if _, err := db.Exec(bootstrapSchemaSQL); err != nil {
		return err
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		if _, err := db.Exec(bootstrapSeedSQL); err != nil {
			return err
		}
	}
	return nil
}
