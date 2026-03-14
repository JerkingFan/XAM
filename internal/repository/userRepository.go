package repository

import (
	"context"
	"errors"
	"xam/internal/domain"
)

var ErrNotFound = errors.New("user not found")

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	Create(ctx context.Context, user *domain.User) error
}
