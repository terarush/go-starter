package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go-starter/internal/pkg/utils"
	"go-starter/modules/roles/domain/entity"
	"go-starter/modules/roles/domain/repository"
	"gorm.io/gorm"
)

var (
	ErrRoleNotFound           = utils.NewAppError("ROLE_NOT_FOUND", "role not found")
	ErrRoleNameRequired       = utils.NewAppError("ROLE_NAME_REQUIRED", "role name is required")
	ErrRoleNameDuplicate      = utils.NewAppError("ROLE_NAME_DUPLICATE", "role name already exists")
	ErrCannotDeleteSystemRole = utils.NewAppError("ROLE_SYSTEM_CANNOT_DELETE", "system roles cannot be deleted")
	ErrRoleHasAssignedUsers   = utils.NewAppError("ROLE_HAS_ASSIGNED_USERS", "role is still assigned to users")
	ErrInvalidMenuKey         = utils.NewAppError("ROLE_INVALID_MENU_KEY", "invalid menu key provided")
)

type RoleService struct {
	repo repository.RoleRepository
}

func NewRoleService(repo repository.RoleRepository) *RoleService {
	return &RoleService{repo: repo}
}

func (s *RoleService) GetAllRoles(ctx context.Context) ([]entity.Role, error) {
	return s.repo.FindAll(ctx)
}

func (s *RoleService) GetRoleByID(ctx context.Context, id string) (*entity.Role, error) {
	role, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRoleNotFound
		}
		return nil, err
	}
	return role, nil
}

func (s *RoleService) CreateRole(ctx context.Context, name, description string, menuKeys []string) (*entity.Role, error) {
	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		return nil, ErrRoleNameRequired
	}

	existing, err := s.repo.FindByName(ctx, trimmedName)
	if err == nil && existing != nil {
		return nil, ErrRoleNameDuplicate
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// Validate menu keys
	for _, k := range menuKeys {
		if !IsValidMenuKey(k) {
			return nil, fmt.Errorf("%w: %s", ErrInvalidMenuKey, k)
		}
	}

	role := &entity.Role{
		ID:          utils.NewUUIDv7(),
		Name:        trimmedName,
		Description: strings.TrimSpace(description),
		IsSystem:    false,
	}

	perms := make([]entity.RolePermission, 0, len(menuKeys))
	for _, k := range menuKeys {
		perms = append(perms, entity.RolePermission{
			RoleID:  role.ID,
			MenuKey: k,
		})
	}
	role.Permissions = perms

	if err := s.repo.Create(ctx, role); err != nil {
		return nil, err
	}

	return role, nil
}

func (s *RoleService) UpdateRole(ctx context.Context, id, name, description string, menuKeys []string) (*entity.Role, error) {
	role, err := s.GetRoleByID(ctx, id)
	if err != nil {
		return nil, err
	}

	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		return nil, ErrRoleNameRequired
	}

	if trimmedName != role.Name {
		existing, err := s.repo.FindByName(ctx, trimmedName)
		if err == nil && existing != nil {
			return nil, ErrRoleNameDuplicate
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		role.Name = trimmedName
	}

	role.Description = strings.TrimSpace(description)

	for _, k := range menuKeys {
		if !IsValidMenuKey(k) {
			return nil, fmt.Errorf("%w: %s", ErrInvalidMenuKey, k)
		}
	}

	if err := s.repo.Update(ctx, role, menuKeys); err != nil {
		return nil, err
	}

	return s.GetRoleByID(ctx, id)
}

func (s *RoleService) DeleteRole(ctx context.Context, id string) error {
	role, err := s.GetRoleByID(ctx, id)
	if err != nil {
		return err
	}

	if role.IsSystem {
		return ErrCannotDeleteSystemRole
	}

	userCount, err := s.repo.CountUsersByRoleID(ctx, id)
	if err != nil {
		return err
	}

	if userCount > 0 {
		return fmt.Errorf("%w: %d pengguna terikat", ErrRoleHasAssignedUsers, userCount)
	}

	return s.repo.Delete(ctx, id)
}
