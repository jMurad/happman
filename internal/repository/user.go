package repository

import "happman/internal/domain"

type UserRepository interface {
	FindByUsername(username string) (*domain.User, error)
}
