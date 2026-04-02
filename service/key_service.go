package service

import (
	"transport_card_api/models"
	"transport_card_api/repository"
)

type KeyService struct {
	repo *repository.Repository
}

func NewKeyService(repo *repository.Repository) *KeyService {
	return &KeyService{repo: repo}
}

func (s *KeyService) CreateKey(k *models.Key) error {
	return s.repo.CreateKey(k)
}

func (s *KeyService) GetAllKeys() ([]models.Key, error) {
	return s.repo.GetAllKeys()
}

func (s *KeyService) GetKeyByID(id int) (*models.Key, error) {
	return s.repo.GetKeyByID(id)
}

func (s *KeyService) UpdateKey(k *models.Key) error {
	return s.repo.UpdateKey(k)
}

func (s *KeyService) DeleteKey(id int) error {
	return s.repo.DeleteKey(id)
}
