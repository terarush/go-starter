package service

import (
	"context"
	"testing"

	"go-starter/modules/users/domain/entity"
)

type mockUserRepo struct {
	users map[string]*entity.User
}

func (m *mockUserRepo) Create(_ context.Context, u *entity.User) error {
	m.users[u.ID] = u
	return nil
}

func (m *mockUserRepo) Update(_ context.Context, u *entity.User) error {
	m.users[u.ID] = u
	return nil
}

func (m *mockUserRepo) FindByID(_ context.Context, id string) (*entity.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, nil
	}
	return u, nil
}

func (m *mockUserRepo) FindByEmail(_ context.Context, email string) (*entity.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, nil
}

func (m *mockUserRepo) FindByUsername(_ context.Context, username string) (*entity.User, error) {
	for _, u := range m.users {
		if u.Username == username {
			return u, nil
		}
	}
	return nil, nil
}

func (m *mockUserRepo) FindByGoogleID(_ context.Context, googleID string) (*entity.User, error) {
	for _, u := range m.users {
		if u.GoogleID == googleID {
			return u, nil
		}
	}
	return nil, nil
}

func (m *mockUserRepo) FindAll(_ context.Context) ([]*entity.User, error) {
	var list []*entity.User
	for _, u := range m.users {
		list = append(list, u)
	}
	return list, nil
}

func (m *mockUserRepo) UpdatePasswordByEmail(_ context.Context, email, hashedPassword string) error {
	for _, u := range m.users {
		if u.Email == email {
			u.Password = hashedPassword
			return nil
		}
	}
	return nil
}

func (m *mockUserRepo) DeleteProfileLinksByUserID(_ context.Context, userID string) error {
	return nil
}

func (m *mockUserRepo) Delete(_ context.Context, id string) error {
	delete(m.users, id)
	return nil
}

func TestUserService_GetUserByID(t *testing.T) {
	ctx := context.Background()
	repo := &mockUserRepo{
		users: map[string]*entity.User{"user-1": {ID: "user-1", FirstName: "John", Email: "john@test.com"}},
	}
	svc := NewUserService(repo)

	user, err := svc.GetUserByID(ctx, "user-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.FirstName != "John" {
		t.Errorf("expected John, got %s", user.FirstName)
	}

	_, err = svc.GetUserByID(ctx, "non-existent")
	if err != ErrUserNotFound {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}

func TestUserService_GetUserByUsername(t *testing.T) {
	ctx := context.Background()
	repo := &mockUserRepo{
		users: map[string]*entity.User{"user-1": {ID: "user-1", Username: "johndoe"}},
	}
	svc := NewUserService(repo)

	user, err := svc.GetUserByUsername(ctx, "johndoe")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.ID != "user-1" {
		t.Errorf("expected ID user-1, got %s", user.ID)
	}
}

func TestUserService_UpdateUser(t *testing.T) {
	ctx := context.Background()
	repo := &mockUserRepo{
		users: map[string]*entity.User{"user-1": {ID: "user-1", FirstName: "Old"}},
	}
	svc := NewUserService(repo)

	err := svc.UpdateUser(ctx, &entity.User{ID: "user-1", FirstName: "New"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.users["user-1"].FirstName != "New" {
		t.Errorf("expected New, got %s", repo.users["user-1"].FirstName)
	}

	err = svc.UpdateUser(ctx, &entity.User{ID: "missing", FirstName: "X"})
	if err != ErrUserNotFound {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}

func TestUserService_DeleteUser(t *testing.T) {
	ctx := context.Background()
	repo := &mockUserRepo{
		users: map[string]*entity.User{"user-1": {ID: "user-1", FirstName: "John"}},
	}
	svc := NewUserService(repo)

	err := svc.DeleteUser(ctx, "user-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := repo.users["user-1"]; ok {
		t.Error("expected user to be deleted")
	}

	err = svc.DeleteUser(ctx, "missing")
	if err != ErrUserNotFound {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}
