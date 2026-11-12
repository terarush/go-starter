package middleware

import "github.com/labstack/echo/v5"

// SecurityHeaders applies baseline HTTP security response headers.
func SecurityHeaders(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		res := c.Response()
		res.Header().Set("X-Content-Type-Options", "nosniff")
		res.Header().Set("X-Frame-Options", "DENY")
		res.Header().Set("X-XSS-Protection", "1; mode=block")
		res.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		return next(c)
	}
}
