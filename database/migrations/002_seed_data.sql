-- +goose Up

INSERT INTO users (login, password, is_admin) VALUES
('admin', 'admin', 1),
('user1', 'pass1', 0),
('user2', 'pass2', 0);

INSERT INTO terminals (serial_number, address, name) VALUES
('T-001', 'ул. Ленина, 1', 'Терминал Центр'),
('T-002', 'ул. Мира, 5', 'Терминал Юг'),
('T-003', 'пр. Победы, 10', 'Терминал Запад');

INSERT INTO keys (key_value) VALUES
('hex-key-001'),
('hex-key-002'),
('hex-key-003');

INSERT INTO cards (card_number, balance, blocked, owner_name, key_id) VALUES
('1001', 5000, 0, 'Иванов И.И.', 1),
('1002', 3000, 0, 'Петров П.П.', 2),
('1003', 1500, 1, 'Сидоров С.С.', 3);

-- +goose Down

DELETE FROM cards WHERE card_number IN ('1001', '1002', '1003');
DELETE FROM keys WHERE key_value IN ('hex-key-001', 'hex-key-002', 'hex-key-003');
DELETE FROM terminals WHERE serial_number IN ('T-001', 'T-002', 'T-003');
DELETE FROM users WHERE login IN ('admin', 'user1', 'user2');
