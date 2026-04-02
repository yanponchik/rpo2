package service

import (
	"database/sql"
	"errors"

	"transport_card_api/models"
	"transport_card_api/repository"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type UserService struct {
	repo *repository.Repository
}

func NewUserService(repo *repository.Repository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetUserByID(id int) (*models.User, error) {
	return s.repo.GetUserByID(id)
}

func (s *UserService) GetUserByLogin(login string) (*models.User, error) {
	return s.repo.GetUserByLogin(login)
}

func (s *UserService) Authenticate(login, password string) (*models.User, error) {
	u, err := s.repo.GetUserByLogin(login)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if u.Password != password {
		return nil, ErrInvalidCredentials
	}
	return u, nil
}

func (s *UserService) CreateUser(u *models.User) error {
	return s.repo.CreateUser(u)
}

func (s *UserService) UpdateUser(u *models.User) error {
	return s.repo.UpdateUser(u)
}

func (s *UserService) DeleteUser(id int) error {
	return s.repo.DeleteUser(id)
}

func (s *UserService) ListAllUsers() ([]models.User, error) {
	return s.repo.ListAllUsers()
}
