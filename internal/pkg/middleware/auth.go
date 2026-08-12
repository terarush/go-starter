package middleware

import (
	"fmt"
	"ruang-tukar/internal/pkg/jwt"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
)

var jwtService jwt.JWT

func InitializeAuth(service jwt.JWT) {
	jwtService = service
}

func Auth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		authHeader := c.Request().Header.Get("Authorization")
		if authHeader == "" {
			return c.JSON(http.StatusUnauthorized, map[string]interface{}{
				"error":   "Header Authorization tidak ditemukan",
				"message": "Tidak memiliki akses",
			})
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			return c.JSON(http.StatusUnauthorized, map[string]interface{}{
				"error":   "Format header Authorization tidak valid",
				"message": "Tidak memiliki akses",
			})
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")

		claims, err := jwtService.ParseToken(token)
		if err != nil {
			return c.JSON(http.StatusUnauthorized, map[string]interface{}{
				"error":   fmt.Sprintf("Token tidak valid: %v", err),
				"message": "Tidak memiliki akses",
			})
		}

		c.Set("user", claims)

		return next(c)
	}
}
