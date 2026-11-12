package repository

import (
	"context"

	"go-starter/modules/roles/domain/entity"
)

type RoleRepository interface {
	FindAll(ctx context.Context) ([]entity.Role, error)
	FindByID(ctx context.Context, id string) (*entity.Role, error)
	FindByName(ctx context.Context, name string) (*entity.Role, error)
	Create(ctx context.Context, role *entity.Role) error
	Update(ctx context.Context, role *entity.Role, menuKeys []string) error
	Delete(ctx context.Context, id string) error
	CountUsersByRoleID(ctx context.Context, roleID string) (int64, error)
}
