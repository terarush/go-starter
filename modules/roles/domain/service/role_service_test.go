package service_test

import (
	"context"
	"errors"
	"testing"

	"go-starter/modules/roles/domain/entity"
	"go-starter/modules/roles/domain/service"
	"gorm.io/gorm"
)

type mockRoleRepo struct {
	roles      map[string]*entity.Role
	userCounts map[string]int64
}

func newMockRoleRepo() *mockRoleRepo {
	return &mockRoleRepo{
		roles:      make(map[string]*entity.Role),
		userCounts: make(map[string]int64),
	}
}

func (m *mockRoleRepo) FindAll(ctx context.Context) ([]entity.Role, error) {
	out := make([]entity.Role, 0, len(m.roles))
	for _, r := range m.roles {
		out = append(out, *r)
	}
	return out, nil
}

func (m *mockRoleRepo) FindByID(ctx context.Context, id string) (*entity.Role, error) {
	r, ok := m.roles[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return r, nil
}

func (m *mockRoleRepo) FindByName(ctx context.Context, name string) (*entity.Role, error) {
	for _, r := range m.roles {
		if r.Name == name {
			return r, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockRoleRepo) Create(ctx context.Context, role *entity.Role) error {
	m.roles[role.ID] = role
	return nil
}

func (m *mockRoleRepo) Update(ctx context.Context, role *entity.Role, menuKeys []string) error {
	perms := make([]entity.RolePermission, 0, len(menuKeys))
	for _, k := range menuKeys {
		perms = append(perms, entity.RolePermission{RoleID: role.ID, MenuKey: k})
	}
	role.Permissions = perms
	m.roles[role.ID] = role
	return nil
}

func (m *mockRoleRepo) Delete(ctx context.Context, id string) error {
	delete(m.roles, id)
	return nil
}

func (m *mockRoleRepo) CountUsersByRoleID(ctx context.Context, roleID string) (int64, error) {
	return m.userCounts[roleID], nil
}

func TestRoleService_CreateRole_Success(t *testing.T) {
	repo := newMockRoleRepo()
	svc := service.NewRoleService(repo)

	role, err := svc.CreateRole(context.Background(), "Staff", "Staff role", []string{"workspace.dashboard"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if role.Name != "Staff" {
		t.Errorf("expected role name Staff, got %s", role.Name)
	}
	if len(role.Permissions) != 1 || role.Permissions[0].MenuKey != "workspace.dashboard" {
		t.Fatalf("expected 1 permission workspace.dashboard, got %v", role.Permissions)
	}
}

func TestRoleService_CreateRole_InvalidMenuKey(t *testing.T) {
	repo := newMockRoleRepo()
	svc := service.NewRoleService(repo)

	_, err := svc.CreateRole(context.Background(), "Staff", "", []string{"invalid.menu.key"})
	if err == nil {
		t.Fatal("expected error for invalid menu key, got nil")
	}
}

func TestRoleService_DeleteRole_SystemRole(t *testing.T) {
	repo := newMockRoleRepo()
	repo.roles["sys-1"] = &entity.Role{ID: "sys-1", Name: "User", IsSystem: true}
	svc := service.NewRoleService(repo)

	err := svc.DeleteRole(context.Background(), "sys-1")
	if !errors.Is(err, service.ErrCannotDeleteSystemRole) {
		t.Fatalf("expected ErrCannotDeleteSystemRole, got %v", err)
	}
}

func TestRoleService_DeleteRole_AssignedUsers(t *testing.T) {
	repo := newMockRoleRepo()
	repo.roles["role-1"] = &entity.Role{ID: "role-1", Name: "Custom Role", IsSystem: false}
	repo.userCounts["role-1"] = 3
	svc := service.NewRoleService(repo)

	err := svc.DeleteRole(context.Background(), "role-1")
	if !errors.Is(err, service.ErrRoleHasAssignedUsers) {
		t.Fatalf("expected ErrRoleHasAssignedUsers, got %v", err)
	}
}
