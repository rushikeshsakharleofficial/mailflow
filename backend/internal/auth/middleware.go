package auth

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

const UserIDKey = "userID"

func Middleware(secret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			header := c.Request().Header.Get("Authorization")
			var tokenStr string
			if strings.HasPrefix(header, "Bearer ") {
				tokenStr = strings.TrimPrefix(header, "Bearer ")
			}
			// Also accept token from query param (for WebSocket)
			if tokenStr == "" {
				tokenStr = c.QueryParam("token")
			}
			if tokenStr == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing token")
			}
			claims, err := ParseToken(tokenStr, secret)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid token")
			}
			c.Set(UserIDKey, claims.UserID)
			return next(c)
		}
	}
}

func GetUserID(c echo.Context) string {
	v, _ := c.Get(UserIDKey).(string)
	return v
}
