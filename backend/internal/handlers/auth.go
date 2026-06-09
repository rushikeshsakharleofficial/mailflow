package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	internauth "mailflow/internal/auth"
	"mailflow/internal/config"
	"mailflow/internal/models"
)

// refreshKey returns the Redis key for a refresh token.
func refreshKey(token string) string { return "refresh:" + token }

type AuthHandler struct {
	db     *pgxpool.Pool
	rdb    *redis.Client
	cfg    *config.Config
	google *oauth2.Config
}

func NewAuthHandler(db *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) *AuthHandler {
	googleCfg := &oauth2.Config{
		ClientID:     cfg.GoogleClientID,
		ClientSecret: cfg.GoogleClientSecret,
		RedirectURL:  cfg.GoogleRedirectURL,
		Scopes:       []string{"openid", "email", "profile", "https://mail.google.com/"},
		Endpoint:     google.Endpoint,
	}
	return &AuthHandler{db: db, rdb: rdb, cfg: cfg, google: googleCfg}
}

type registerReq struct {
	Email    string `json:"email" validate:"required,email"`
	Name     string `json:"name" validate:"required"`
	Password string `json:"password" validate:"required,min=8"`
}

func (h *AuthHandler) Register(c echo.Context) error {
	var req registerReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := c.Validate(req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "hash error")
	}
	var userID string
	err = h.db.QueryRow(context.Background(),
		`INSERT INTO users (email, name, password_hash) VALUES ($1, $2, $3)
		 ON CONFLICT (email) DO NOTHING RETURNING id`,
		req.Email, req.Name, string(hash),
	).Scan(&userID)
	if err != nil || userID == "" {
		return echo.NewHTTPError(http.StatusConflict, "email already registered")
	}
	return h.issueTokenResponse(c, userID)
}

type loginReq struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func (h *AuthHandler) Login(c echo.Context) error {
	var req loginReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := c.Validate(req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	var user models.User
	var hash string
	err := h.db.QueryRow(context.Background(),
		`SELECT id, email, name, password_hash FROM users WHERE email = $1`, req.Email,
	).Scan(&user.ID, &user.Email, &user.Name, &hash)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "invalid credentials")
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "invalid credentials")
	}
	return h.issueTokenResponse(c, user.ID)
}

func (h *AuthHandler) Logout(c echo.Context) error {
	// Delete the refresh token from Redis if present in request body.
	var req struct {
		RefreshToken string `json:"refreshToken"`
	}
	// Best-effort decode; ignore bind errors (cookie-only logout is also valid).
	_ = c.Bind(&req)
	if req.RefreshToken != "" {
		h.rdb.Del(context.Background(), refreshKey(req.RefreshToken))
	}
	c.SetCookie(&http.Cookie{
		Name: "refresh_token", Value: "", MaxAge: -1,
		Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
	})
	return c.JSON(http.StatusOK, map[string]string{"message": "logged out"})
}

// Refresh validates a refresh token stored in Redis and issues a new access token.
func (h *AuthHandler) Refresh(c echo.Context) error {
	var req struct {
		RefreshToken string `json:"refreshToken" validate:"required"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "bad request")
	}
	if err := c.Validate(req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "refreshToken is required")
	}

	// Validate the token signature/expiry first.
	if _, err := internauth.ParseToken(req.RefreshToken, h.cfg.JWTSecret); err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "invalid refresh token")
	}

	// Look up userID stored in Redis.
	userID, err := h.rdb.Get(context.Background(), refreshKey(req.RefreshToken)).Result()
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "refresh token expired or revoked")
	}

	access, err := internauth.GenerateToken(userID, h.cfg.JWTSecret, 15*time.Minute)
	if err != nil {
		log.Printf("refresh: generate access token: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
	return c.JSON(http.StatusOK, map[string]string{"accessToken": access})
}

func (h *AuthHandler) Me(c echo.Context) error {
	userID := internauth.GetUserID(c)
	var user models.User
	err := h.db.QueryRow(context.Background(),
		`SELECT id, email, name, created_at FROM users WHERE id = $1`, userID,
	).Scan(&user.ID, &user.Email, &user.Name, &user.CreatedAt)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "user not found")
	}
	return c.JSON(http.StatusOK, user)
}

func (h *AuthHandler) GoogleURL(c echo.Context) error {
	state := generateState()
	h.rdb.Set(context.Background(), "oauth_state:"+state, "1", 5*time.Minute)
	url := h.google.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)
	return c.JSON(http.StatusOK, map[string]string{"url": url})
}

func (h *AuthHandler) OutlookURL(c echo.Context) error {
	return echo.NewHTTPError(http.StatusNotImplemented, "Outlook OAuth not yet configured")
}

func (h *AuthHandler) ZohoURL(c echo.Context) error {
	return echo.NewHTTPError(http.StatusNotImplemented, "Zoho OAuth not yet configured")
}

func (h *AuthHandler) GoogleCallback(c echo.Context) error {
	state := c.QueryParam("state")
	code := c.QueryParam("code")
	if state == "" || code == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "missing state or code")
	}
	stored := h.rdb.GetDel(context.Background(), "oauth_state:"+state)
	if stored.Err() != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid state")
	}

	token, err := h.google.Exchange(context.Background(), code)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "token exchange failed")
	}

	userInfo, err := getGoogleUserInfo(token.AccessToken)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get user info")
	}

	// Upsert user
	var userID string
	if err := h.db.QueryRow(context.Background(),
		`INSERT INTO users (email, name) VALUES ($1, $2)
		 ON CONFLICT (email) DO UPDATE SET name = EXCLUDED.name
		 RETURNING id`,
		userInfo["email"], userInfo["name"],
	).Scan(&userID); err != nil || userID == "" {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to upsert user")
	}

	// Upsert account
	expiry := token.Expiry
	if _, err := h.db.Exec(context.Background(),
		`INSERT INTO accounts (user_id, provider, email, display_name, access_token, refresh_token, token_expiry)
		 VALUES ($1, 'google', $2, $3, $4, $5, $6)
		 ON CONFLICT (user_id, email) DO UPDATE
		 SET access_token = EXCLUDED.access_token, refresh_token = EXCLUDED.refresh_token,
		     token_expiry = EXCLUDED.token_expiry`,
		userID, userInfo["email"], userInfo["name"],
		token.AccessToken, token.RefreshToken, expiry,
	); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to upsert account")
	}

	accessToken, _ := internauth.GenerateToken(userID, h.cfg.JWTSecret, 15*time.Minute)
	return c.Redirect(http.StatusFound, fmt.Sprintf("%s/login?token=%s", h.cfg.FrontendURL, accessToken))
}

func (h *AuthHandler) issueTokenResponse(c echo.Context, userID string) error {
	const refreshTTL = 7 * 24 * time.Hour
	access, err := internauth.GenerateToken(userID, h.cfg.JWTSecret, 15*time.Minute)
	if err != nil {
		log.Printf("issueTokenResponse: generate access token: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
	refresh, err := internauth.GenerateToken(userID, h.cfg.JWTSecret, refreshTTL)
	if err != nil {
		log.Printf("issueTokenResponse: generate refresh token: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}

	// Persist refresh token → userID in Redis with matching TTL.
	if err := h.rdb.Set(context.Background(), refreshKey(refresh), userID, refreshTTL).Err(); err != nil {
		log.Printf("issueTokenResponse: redis set refresh token: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}

	c.SetCookie(&http.Cookie{
		Name:     "refresh_token",
		Value:    refresh,
		MaxAge:   int(refreshTTL.Seconds()),
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
	return c.JSON(http.StatusOK, map[string]string{
		"accessToken":  access,
		"refreshToken": refresh,
	})
}

func getGoogleUserInfo(token string) (map[string]string, error) {
	httpClient := &http.Client{Timeout: 10 * time.Second}
	resp, err := httpClient.Get("https://www.googleapis.com/oauth2/v2/userinfo?access_token=" + token)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var info map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}
	result := map[string]string{
		"email": fmt.Sprint(info["email"]),
		"name":  fmt.Sprint(info["name"]),
	}
	return result, nil
}

func generateState() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return hex.EncodeToString(b)
}
