-- +goose Up

CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    login TEXT,
    password TEXT,
    is_admin BOOLEAN
);

CREATE TABLE terminals (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    serial_number TEXT,
    address TEXT,
    name TEXT
);

CREATE TABLE keys (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    key_value TEXT
);

CREATE TABLE cards (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    card_number TEXT,
    balance REAL,
    blocked BOOLEAN,
    owner_name TEXT,
    key_id INTEGER,
    FOREIGN KEY(key_id) REFERENCES keys(id)
);

CREATE TABLE transactions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    amount REAL,
    card_id INTEGER,
    terminal_id INTEGER,
    created_at DATETIME,
    FOREIGN KEY(card_id) REFERENCES cards(id),
    FOREIGN KEY(terminal_id) REFERENCES terminals(id)
);

-- +goose Down

DROP TABLE transactions;
DROP TABLE cards;
DROP TABLE terminals;
DROP TABLE keys;
DROP TABLE users;