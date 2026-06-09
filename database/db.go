package database

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

// InitDB открывает SQLite. Путь: переменная DATABASE_PATH или ./database.db относительно рабочей директории.
// После открытия применяется схема и при пустой БД — демо-данные (admin/admin и т.д.).
func InitDB() (*sql.DB, error) {
	p := os.Getenv("DATABASE_PATH")
	if p == "" {
		p = filepath.Join(".", "database.db")
	}
	if dir := filepath.Dir(p); dir != "." && dir != "" { //получает директорию из пути
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite3", p) //открывает SQLite3 базу данных
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil { //проверяет соединение с базой данных
		_ = db.Close()
		return nil, err
	}
	if err := ApplyBootstrap(db); err != nil { //применяет схему и демо-данные
		_ = db.Close()
		return nil, err
	}
	return db, nil
}
