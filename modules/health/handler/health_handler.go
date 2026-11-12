package handler

import (
	"os"
	"time"

	"go-starter/internal/pkg/config"
	"go-starter/internal/pkg/database"
	"go-starter/internal/pkg/utils"
	healthErrs "go-starter/modules/health/errs"

	"github.com/labstack/echo/v5"
)

type HealthHandler struct {
	startTime time.Time
	r         *utils.Response
}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{startTime: time.Now(), r: &utils.Response{}}
}

func (h *HealthHandler) Check(c *echo.Context) error {
	defaultNode := "unknown"
	if hostname, err := os.Hostname(); err == nil {
		defaultNode = hostname
	}
	instanceID := config.GetStringOrDefault("APP_INSTANCE_ID", defaultNode)
	c.Response().Header().Set("X-Backend-Node", instanceID)

	dbStatus := "ok"
	if database.DB != nil {
		db, err := database.DB.DB()
		if err != nil {
			dbStatus = healthErrs.ErrDatabaseUnavailable.Error()
		} else if err := db.Ping(); err != nil {
			dbStatus = healthErrs.FormatDatabaseError(err)
		}
	} else {
		dbStatus = "not initialized"
	}

	return h.r.SuccessResponse(c, map[string]any{
		"status":    "ok",
		"instance":  instanceID,
		"uptime":    time.Since(h.startTime).String(),
		"database":  dbStatus,
		"timestamp": time.Now().Format(time.RFC3339),
	}, "ok")
}
