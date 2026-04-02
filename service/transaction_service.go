package service

import (
	"errors"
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
	return s.repo.CreateTransaction(t)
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
