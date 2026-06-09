package service

import (
	"errors"
	"fmt"
	"strings"
	"transport_card_api/models"
	"transport_card_api/repository"
)

type TransactionService struct {
	CardRepo repository.CardRepository
	repo     *repository.Repository
}

func NewTransactionService(repo *repository.Repository) *TransactionService {
	return &TransactionService{
		CardRepo: repo,
		repo:     repo,
	}
}

func (s *TransactionService) AuthorizePayment(cardNumber string, amount float64) (bool, error) {
	card, err := s.CardRepo.GetByNumber(cardNumber)
	if err != nil {
		return false, err
	}

	if card.Blocked {
		return false, errors.New("Карта заблокирована")
	}

	if float64(card.Balance) < amount {
		return false, errors.New("недостаточно средств на карте")
	}

	return true, nil
}

func (s *TransactionService) CreateTransaction(t *models.Transaction) error {
	if t.Amount == 0 {
		return errors.New("сумма операции не может быть 0")
	}
	if t.Terminal_id <= 0 {
		return errors.New("укажите id терминала")
	}
	card, err := s.repo.GetCardByID(t.Card_id)
	if err != nil {
		return err
	}
	if card.Blocked {
		return errors.New("карта заблокирована")
	}
	newBalance := card.Balance + t.Amount
	if newBalance < 0 {
		return errors.New("недостаточно средств на карте")
	}
	if err := s.repo.CreateTransaction(t); err != nil {
		return err
	}
	return s.repo.UpdateCardBalance(card.ID, newBalance)
}

func (s *TransactionService) CompleteTerminalOperation(cardNumber string, amount int, balanceAfter int, terminalID int) (*models.Transaction, *models.Card, error) {
	if amount == 0 {
		return nil, nil, errors.New("сумма операции не может быть 0")
	}
	if balanceAfter < 0 {
		return nil, nil, errors.New("баланс после операции не может быть отрицательным")
	}

	card, err := s.CardRepo.GetByNumber(strings.TrimSpace(cardNumber))
	if err != nil {
		return nil, nil, err
	}
	if card.Blocked {
		return nil, nil, errors.New("Карта заблокирована")
	}

	expectedBalance := card.Balance + amount
	if expectedBalance != balanceAfter {
		return nil, nil, fmt.Errorf("баланс не совпадает: backend ожидает %d, терминал отправил %d", expectedBalance, balanceAfter)
	}

	if err := s.repo.UpdateCardBalance(card.ID, balanceAfter); err != nil {
		return nil, nil, err
	}

	tx := &models.Transaction{
		Amount:      amount,
		Card_id:     card.ID,
		Terminal_id: terminalID,
	}
	if err := s.repo.CreateTransaction(tx); err != nil {
		return nil, nil, err
	}
	card.Balance = balanceAfter

	return tx, card, nil
}

func (s *TransactionService) GetTransactionByID(id int) (*models.Transaction, error) {
	return s.repo.GetTransactionByID(id)
}

func (s *TransactionService) UpdateTransaction(t *models.Transaction) error {
	return s.repo.UpdateTransaction(t)
}

func (s *TransactionService) DeleteTransaction(id int) error {
	return s.repo.DeleteTransaction(id)
}

func (s *TransactionService) ListAllTransactions() ([]models.Transaction, error) {
	return s.repo.ListAllTransactions()
}

func (s *TransactionService) ListTransactionsForUser(userID int) ([]models.Transaction, error) {
	return s.repo.ListTransactionsByUserID(userID)
}

func (s *TransactionService) TransactionVisibleToUser(txID, userID int) (bool, error) {
	t, err := s.repo.GetTransactionByID(txID)
	if err != nil {
		return false, err
	}
	return s.repo.CardBelongsToUser(t.Card_id, userID)
}

func (s *TransactionService) CardBelongsToUser(cardID, userID int) (bool, error) {
	return s.repo.CardBelongsToUser(cardID, userID)
}

// CardIDByNumber ищет карту по номеру (как в БД, строка).
func (s *TransactionService) CardIDByNumber(cardNumber string) (int, error) {
	c, err := s.CardRepo.GetByNumber(strings.TrimSpace(cardNumber))
	if err != nil {
		return 0, err
	}
	return c.ID, nil
}
