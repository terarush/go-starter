package repository

import (
	"context"

	"go-starter/modules/users/domain/entity"
)

// UserRepository defines the user repository interface
type UserRepository interface {
	FindAll(ctx context.Context) ([]*entity.User, error)
	FindByID(ctx context.Context, id string) (*entity.User, error)
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	FindByUsername(ctx context.Context, username string) (*entity.User, error)
	FindByGoogleID(ctx context.Context, googleID string) (*entity.User, error)
	Create(ctx context.Context, user *entity.User) error
	Update(ctx context.Context, user *entity.User) error
	UpdatePasswordByEmail(ctx context.Context, email, hashedPassword string) error
	DeleteProfileLinksByUserID(ctx context.Context, userID string) error
	Delete(ctx context.Context, id string) error
}
