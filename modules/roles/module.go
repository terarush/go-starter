package roles

import (
	"fmt"

	"go-starter/internal/pkg/bus"
	"go-starter/internal/pkg/database"
	"go-starter/internal/pkg/logger"
	"go-starter/modules/roles/domain/entity"
	"go-starter/modules/roles/domain/repository"
	"go-starter/modules/roles/domain/service"
	"go-starter/modules/roles/handler"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

type Module struct {
	db      *gorm.DB
	logger  *logger.Logger
	service *service.RoleService
	handler *handler.RoleHandler
}

func NewModule() *Module {
	return &Module{}
}

func (m *Module) Name() string {
	return "roles"
}

func (m *Module) Initialize(db *gorm.DB, log *logger.Logger, event *bus.EventBus) error {
	m.db = db
	m.logger = log

	repo := repository.NewRoleRepositoryImpl(db)
	m.service = service.NewRoleService(repo)
	m.handler = handler.NewRoleHandler(m.service)

	return nil
}

func (m *Module) RegisterRoutes(e *echo.Echo, basePath string) {
	m.handler.RegisterRoutes(e, basePath)
}

func (m *Module) Migrations() error {
	if err := m.db.AutoMigrate(
		&entity.Role{},
		&entity.RolePermission{},
	); err != nil {
		return err
	}

	// Seed minimal default system role: User
	type defaultRoleSeed struct {
		Name        string
		Description string
		Permissions []string
	}

	seeds := []defaultRoleSeed{
		{
			Name:        "User",
			Description: "Default system role for standard users",
			Permissions: []string{
				"workspace.dashboard",
				"settings.profile",
			},
		},
	}

	for _, s := range seeds {
		var role entity.Role
		err := m.db.Where("name = ?", s.Name).First(&role).Error
		if err != nil {
			newRole := entity.Role{
				Name:        s.Name,
				Description: s.Description,
				IsSystem:    true,
			}
			for _, k := range s.Permissions {
				newRole.Permissions = append(newRole.Permissions, entity.RolePermission{MenuKey: k})
			}
			if err := m.db.Create(&newRole).Error; err != nil {
				m.logger.Warn("Failed to seed default role %s: %v", s.Name, err)
			}
		} else if !role.IsSystem {
			m.db.Model(&role).Update("is_system", true)
		}
	}

	usersTable := database.T("users")
	// If users table has role column, promote legacy admin users
	if m.db.Migrator().HasColumn(usersTable, "role") && m.db.Migrator().HasColumn(usersTable, "is_admin") {
		m.db.Exec(fmt.Sprintf("UPDATE %s SET is_admin = true WHERE (role = 'admin' OR role = 'super_admin') AND is_admin = false", usersTable))
	}

	// Assign User role to users without role_id
	var userRole entity.Role
	if err := m.db.Where("name = ?", "User").First(&userRole).Error; err == nil && userRole.ID != "" {
		if m.db.Migrator().HasColumn(usersTable, "role_id") && m.db.Migrator().HasColumn(usersTable, "is_admin") {
			m.db.Exec(fmt.Sprintf("UPDATE %s SET role_id = ? WHERE role_id IS NULL AND is_admin = false", usersTable), userRole.ID)
		}
	}

	return nil
}

func (m *Module) Logger() *logger.Logger {
	return m.logger
}
