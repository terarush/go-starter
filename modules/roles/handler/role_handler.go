package handler

import (
	"strings"

	"go-starter/internal/pkg/middleware"
	"go-starter/internal/pkg/utils"
	"go-starter/modules/roles/domain/service"
	"go-starter/modules/roles/dto/request"
	"go-starter/modules/roles/dto/response"

	"github.com/labstack/echo/v5"
)

type RoleHandler struct {
	service *service.RoleService
	r       *utils.Response
}

func NewRoleHandler(service *service.RoleService) *RoleHandler {
	return &RoleHandler{
		service: service,
		r:       &utils.Response{},
	}
}

func (h *RoleHandler) GetMenuRegistry(c *echo.Context) error {
	registry := service.GetMenuRegistry()
	return h.r.SuccessResponse(c, registry, "ok")
}

func (h *RoleHandler) GetAllRoles(c *echo.Context) error {
	ctx := c.Request().Context()
	roles, err := h.service.GetAllRoles(ctx)
	if err != nil {
		return h.r.InternalServerErrorResponse(c, err)
	}
	return h.r.SuccessResponse(c, response.FromEntities(roles), "ok")
}

func (h *RoleHandler) GetRole(c *echo.Context) error {
	ctx := c.Request().Context()
	id := strings.TrimSpace(c.Param("id"))
	role, err := h.service.GetRoleByID(ctx, id)
	if err != nil {
		return h.r.NotFoundResponse(c, err)
	}
	return h.r.SuccessResponse(c, response.FromEntity(role), "ok")
}

func (h *RoleHandler) CreateRole(c *echo.Context) error {
	ctx := c.Request().Context()
	var req request.CreateRoleRequest
	if err := c.Bind(&req); err != nil {
		return h.r.BadRequestResponse(c, utils.NewAppError(utils.CodeBadRequest, "Invalid payload format"))
	}

	role, err := h.service.CreateRole(ctx, req.Name, req.Description, req.MenuKeys)
	if err != nil {
		return h.r.BadRequestResponse(c, err)
	}

	return h.r.CreatedResponse(c, response.FromEntity(role), "Role created successfully")
}

func (h *RoleHandler) UpdateRole(c *echo.Context) error {
	ctx := c.Request().Context()
	id := strings.TrimSpace(c.Param("id"))
	var req request.UpdateRoleRequest
	if err := c.Bind(&req); err != nil {
		return h.r.BadRequestResponse(c, utils.NewAppError(utils.CodeBadRequest, "Invalid payload format"))
	}

	role, err := h.service.UpdateRole(ctx, id, req.Name, req.Description, req.MenuKeys)
	if err != nil {
		return h.r.BadRequestResponse(c, err)
	}

	return h.r.SuccessResponse(c, response.FromEntity(role), "Role updated successfully")
}

func (h *RoleHandler) DeleteRole(c *echo.Context) error {
	ctx := c.Request().Context()
	id := strings.TrimSpace(c.Param("id"))
	if err := h.service.DeleteRole(ctx, id); err != nil {
		return h.r.BadRequestResponse(c, err)
	}

	return h.r.SuccessResponse(c, nil, "Role deleted successfully")
}

func (h *RoleHandler) RegisterRoutes(e *echo.Echo, basePath string) {
	group := e.Group(basePath+"/roles", middleware.RequireSuperAdmin)
	group.GET("/menu-registry", h.GetMenuRegistry)
	group.GET("", h.GetAllRoles)
	group.GET("/:id", h.GetRole)
	group.POST("", h.CreateRole)
	group.PUT("/:id", h.UpdateRole)
	group.DELETE("/:id", h.DeleteRole)
}
