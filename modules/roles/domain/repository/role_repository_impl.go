package repository

import (
	"context"

	"go-starter/internal/pkg/database"
	"go-starter/modules/roles/domain/entity"

	"gorm.io/gorm"
)

type RoleRepositoryImpl struct {
	db *gorm.DB
}

func NewRoleRepositoryImpl(db *gorm.DB) RoleRepository {
	return &RoleRepositoryImpl{db: db}
}

func (r *RoleRepositoryImpl) FindAll(ctx context.Context) ([]entity.Role, error) {
	var roles []entity.Role
	err := r.db.WithContext(ctx).Preload("Permissions").Order("created_at asc").Find(&roles).Error
	return roles, err
}

func (r *RoleRepositoryImpl) FindByID(ctx context.Context, id string) (*entity.Role, error) {
	var role entity.Role
	err := r.db.WithContext(ctx).Preload("Permissions").Where("id = ?", id).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *RoleRepositoryImpl) FindByName(ctx context.Context, name string) (*entity.Role, error) {
	var role entity.Role
	err := r.db.WithContext(ctx).Preload("Permissions").Where("name = ?", name).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *RoleRepositoryImpl) Create(ctx context.Context, role *entity.Role) error {
	return r.db.WithContext(ctx).Create(role).Error
}

func (r *RoleRepositoryImpl) Update(ctx context.Context, role *entity.Role, menuKeys []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(role).Error; err != nil {
			return err
		}

		if menuKeys != nil {
			if err := tx.Where("role_id = ?", role.ID).Delete(&entity.RolePermission{}).Error; err != nil {
				return err
			}

			if len(menuKeys) > 0 {
				newPerms := make([]entity.RolePermission, 0, len(menuKeys))
				for _, k := range menuKeys {
					newPerms = append(newPerms, entity.RolePermission{
						RoleID:  role.ID,
						MenuKey: k,
					})
				}
				if err := tx.Create(&newPerms).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
}

func (r *RoleRepositoryImpl) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&entity.Role{}, "id = ?", id).Error
}

func (r *RoleRepositoryImpl) CountUsersByRoleID(ctx context.Context, roleID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Table(database.T("users")).Where("role_id = ?", roleID).Count(&count).Error
	return count, err
}
