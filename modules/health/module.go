package health

import (
	"go-starter/internal/pkg/bus"
	"go-starter/internal/pkg/logger"
	"go-starter/modules/health/handler"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

type Module struct {
	handler *handler.HealthHandler
	logger  *logger.Logger
}

func NewModule() *Module {
	return &Module{
		handler: handler.NewHealthHandler(),
	}
}

func (m *Module) Name() string { return "health" }

func (m *Module) Initialize(db *gorm.DB, log *logger.Logger, event *bus.EventBus) error {
	m.logger = log
	return nil
}

func (m *Module) RegisterRoutes(e *echo.Echo, basePath string) {
	e.GET(basePath+"/health", m.handler.Check)
}

func (m *Module) Migrations() error { return nil }

func (m *Module) Logger() *logger.Logger { return m.logger }
