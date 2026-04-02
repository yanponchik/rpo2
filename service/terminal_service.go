package service

import (
	"transport_card_api/models"
	"transport_card_api/repository"
)

type TerminalService struct {
	repo *repository.Repository
}

func NewTerminalService(repo *repository.Repository) *TerminalService {
	return &TerminalService{repo: repo}
}

func (s *TerminalService) CreateTerminal(t *models.Terminal) error {
	return s.repo.CreateTerminal(t)
}

func (s *TerminalService) GetTerminalByID(id int) (*models.Terminal, error) {
	return s.repo.GetTerminalByID(id)
}

func (s *TerminalService) UpdateTerminal(t *models.Terminal) error {
	return s.repo.UpdateTerminal(t)
}

func (s *TerminalService) DeleteTerminal(id int) error {
	return s.repo.DeleteTerminal(id)
}

func (s *TerminalService) ListAllTerminals() ([]models.Terminal, error) {
	return s.repo.ListAllTerminals()
}
