package repository

import "happman/internal/domain"

type VlessRepository interface {
	Save(c domain.Vless) error
	All() ([]domain.Vless, error)
}
