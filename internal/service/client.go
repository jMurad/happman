package service

import (
	"happman/internal/domain"
	"happman/internal/repository"

	"github.com/google/uuid"
)

type ClientService struct {
	repo repository.ClientRepository
}

func NewClientService(r repository.ClientRepository) *ClientService {
	return &ClientService{repo: r}
}

func (s *ClientService) Create() (domain.Client, error) {
	c := domain.Client{
		ID:   uuid.New().String(),
		UUID: uuid.New().String(),
	}

	err := s.repo.Save(c)
	return c, err
}

func (s *ClientService) List() ([]domain.Client, error) {
	return s.repo.All()
}
