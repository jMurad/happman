package service

import (
	"happman/internal/domain"
	"happman/internal/repository"

	"github.com/google/uuid"
)

type VlessService struct {
	repo repository.VlessRepository
}

func NewVlessService(r repository.VlessRepository) *VlessService {
	return &VlessService{repo: r}
}

func (s *VlessService) Create() (domain.Vless, error) {
	c := domain.Vless{
		ID:   uuid.New().String(),
		UUID: uuid.New().String(),
	}

	err := s.repo.Save(c)
	return c, err
}

func (s *VlessService) List() ([]domain.Vless, error) {
	return s.repo.All()
}
