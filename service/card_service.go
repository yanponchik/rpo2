package service

import (
	"transport_card_api/models"
	"transport_card_api/repository"
)

type CardService struct {
	repo *repository.Repository
}

func NewCardService(repo *repository.Repository) *CardService {
	return &CardService{repo: repo}
}

func (s *CardService) CreateCard(c *models.Card) error {
	return s.repo.CreateCard(c)
}

func (s *CardService) GetCardByID(id int) (*models.Card, error) {
	return s.repo.GetCardByID(id)
}

func (s *CardService) UpdateCard(c *models.Card) error {
	return s.repo.UpdateCard(c)
}

func (s *CardService) DeleteCard(id int) error {
	return s.repo.DeleteCard(id)
}

func (s *CardService) UpdateBalance(cardID int, balance int) error {
	return s.repo.UpdateCardBalance(cardID, balance)
}

func (s *CardService) ListAllCards() ([]models.Card, error) {
	return s.repo.ListAllCards()
}

func (s *CardService) ListCardsByUserID(userID int) ([]models.Card, error) {
	return s.repo.ListCardsByUserID(userID)
}

func (s *CardService) CardBelongsToUser(cardID, userID int) (bool, error) {
	return s.repo.CardBelongsToUser(cardID, userID)
}
