package database

import (
	"database/sql"
	_ "embed"
)

// ensureCardsUserIDColumn добавляет user_id к уже существующей таблице cards (старые БД).
func ensureCardsUserIDColumn(db *sql.DB) error {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('cards') WHERE name = 'user_id'`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	if _, err := db.Exec(`ALTER TABLE cards ADD COLUMN user_id INTEGER REFERENCES users(id)`); err != nil {
		return err
	}
	if _, err := db.Exec(`UPDATE cards SET user_id = (SELECT id FROM users WHERE login = 'user1') WHERE card_number IN ('1001','1003')`); err != nil {
		return err
	}
	if _, err := db.Exec(`UPDATE cards SET user_id = (SELECT id FROM users WHERE login = 'user2') WHERE card_number = '1002'`); err != nil {
		return err
	}
	return nil
}

func ensureColumn(db *sql.DB, table string, column string, definition string) error {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('`+table+`') WHERE name = ?`, column).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	if _, err := db.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + definition); err != nil {
		return err
	}
	return nil
}

// ensureKeysMetadataColumns добавляет метаданные ключей к старым БД.
func ensureKeysMetadataColumns(db *sql.DB) error {
	if err := ensureColumn(db, "keys", "key_type", `key_type TEXT DEFAULT 'B'`); err != nil {
		return err
	}
	if err := ensureColumn(db, "keys", "sector", `sector INTEGER DEFAULT 1`); err != nil {
		return err
	}
	if err := ensureColumn(db, "keys", "description", `description TEXT DEFAULT ''`); err != nil {
		return err
	}
	if _, err := db.Exec(`UPDATE keys SET key_type = 'B' WHERE key_type IS NULL OR key_type = ''`); err != nil {
		return err
	}
	if _, err := db.Exec(`UPDATE keys SET sector = 1 WHERE sector IS NULL OR sector = 0`); err != nil {
		return err
	}
	return nil
}

func ensureDefaultKeyB(db *sql.DB) error {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM keys WHERE UPPER(key_type) = 'B' AND sector = 1`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	_, err := db.Exec(`
		INSERT INTO keys (key_value, key_type, sector, description)
		VALUES ('FFFFFFFFFFFF', 'B', 1, 'MIFARE Classic Key B for transport card data sector')
	`)
	return err
}

//go:embed bootstrap_schema.sql
var bootstrapSchemaSQL string

//go:embed bootstrap_seed.sql
var bootstrapSeedSQL string

// ApplyBootstrap создаёт таблицы при необходимости и один раз заполняет демо-данные, если users пуста.
func ApplyBootstrap(db *sql.DB) error {
	if _, err := db.Exec(bootstrapSchemaSQL); err != nil { //применяет схему базы данных
		return err
	}
	if err := ensureCardsUserIDColumn(db); err != nil {
		return err
	}
	if err := ensureKeysMetadataColumns(db); err != nil {
		return err
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n); err != nil { //получает количество пользователей
		return err
	}
	if n == 0 { //если количество пользователей равно 0 то заполняет демо-данные
		if _, err := db.Exec(bootstrapSeedSQL); err != nil { //заполняет демо-данные
			return err
		}
	}
	if err := ensureDefaultKeyB(db); err != nil {
		return err
	}
	return nil
}
