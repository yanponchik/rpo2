INSERT INTO users (login, password, is_admin) VALUES
('admin', 'admin', 1),
('user1', 'pass1', 0),
('user2', 'pass2', 0);

INSERT INTO terminals (serial_number, address, name) VALUES
('T-001', 'ул. Ленина, 1', 'Терминал Центр'),
('T-002', 'ул. Мира, 5', 'Терминал Юг'),
('T-003', 'пр. Победы, 10', 'Терминал Запад');

INSERT INTO keys (key_value, key_type, sector, description) VALUES
('FFFFFFFFFFFF', 'B', 1, 'MIFARE Classic Key B for transport card data sector'),
('FFFFFFFFFFFF', 'A', 1, 'Default Key A for development'),
('FFFFFFFFFFFF', 'B', 2, 'Reserved Key B for additional card data');

INSERT INTO cards (card_number, balance, blocked, owner_name, key_id, user_id) VALUES
('E2647E05', 5200, 0, 'Ivan Ivanov', 1, (SELECT id FROM users WHERE login = 'user1')),
('1002', 3000, 0, 'Petr Petrov', 2, (SELECT id FROM users WHERE login = 'user2')),
('1003', 1500, 1, 'Sidor Sidorov', 3, (SELECT id FROM users WHERE login = 'user1'));

INSERT INTO transactions (amount, card_id, terminal_id, created_at) VALUES
(-100, (SELECT id FROM cards WHERE card_number = 'E2647E05'), 1, datetime('now', '-2 hours')),
(300, (SELECT id FROM cards WHERE card_number = 'E2647E05'), 1, datetime('now', '-1 hour'));
