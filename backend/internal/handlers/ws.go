package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	internauth "mailflow/internal/auth"
	"mailflow/internal/ws"
)

type WSHandler struct {
	hub *ws.Hub
	cfg interface{ GetJWTSecret() string }
}

type wsConfig struct{ secret string }

func (w *wsConfig) GetJWTSecret() string { return w.secret }

func NewWSHandler(hub *ws.Hub, jwtSecret string) *WSHandler {
	return &WSHandler{hub: hub, cfg: &wsConfig{secret: jwtSecret}}
}

func (h *WSHandler) Handle(c echo.Context) error {
	// Token comes from ?token= query param (auth middleware handles it)
	userID := internauth.GetUserID(c)
	if userID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "missing user")
	}
	h.hub.ServeWS(userID, c.Response().Writer, c.Request())
	return nil
}
