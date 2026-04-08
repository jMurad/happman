package repository

import "happman/internal/domain"

type ClientRepository interface {
	Save(c domain.Client) error
	All() ([]domain.Client, error)
}
