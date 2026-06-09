package handlers

import (
	"context"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	internauth "mailflow/internal/auth"
	"mailflow/internal/config"
	"mailflow/internal/models"
	internalsync "mailflow/internal/sync"
)

type AccountsHandler struct {
	db  *pgxpool.Pool
	cfg *config.Config
}

func NewAccountsHandler(db *pgxpool.Pool, cfg *config.Config) *AccountsHandler {
	return &AccountsHandler{db: db, cfg: cfg}
}

func (h *AccountsHandler) List(c echo.Context) error {
	userID := internauth.GetUserID(c)
	rows, err := h.db.Query(context.Background(),
		`SELECT id, user_id, provider, email, display_name, imap_host, imap_port, imap_tls,
		        smtp_host, smtp_port, smtp_tls, is_active, last_synced_at, created_at
		 FROM accounts WHERE user_id = $1 AND is_active = true ORDER BY created_at`, userID)
	if err != nil {
		log.Printf("accounts.List: query: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
	defer rows.Close()

	var accounts []models.Account
	for rows.Next() {
		var a models.Account
		err := rows.Scan(&a.ID, &a.UserID, &a.Provider, &a.Email, &a.DisplayName,
			&a.IMAPHost, &a.IMAPPort, &a.IMAPTLS,
			&a.SMTPHost, &a.SMTPPort, &a.SMTPTLS,
			&a.IsActive, &a.LastSyncedAt, &a.CreatedAt)
		if err != nil {
			continue
		}
		accounts = append(accounts, a)
	}
	if accounts == nil {
		accounts = []models.Account{}
	}
	return c.JSON(http.StatusOK, accounts)
}

type addSMTPReq struct {
	Email       string `json:"email" validate:"required,email"`
	DisplayName string `json:"displayName"`
	IMAPHost    string `json:"imapHost" validate:"required"`
	IMAPPort    int    `json:"imapPort" validate:"required"`
	IMAPTLS     bool   `json:"imapTls"`
	SMTPHost    string `json:"smtpHost" validate:"required"`
	SMTPPort    int    `json:"smtpPort" validate:"required"`
	SMTPTLS     bool   `json:"smtpTls"`
	Username    string `json:"username" validate:"required"`
	Password    string `json:"password" validate:"required"`
}

func (h *AccountsHandler) AddSMTP(c echo.Context) error {
	userID := internauth.GetUserID(c)
	var req addSMTPReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := c.Validate(req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	encPwd, err := internauth.Encrypt(req.Password, h.cfg.AESKey)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "encrypt error")
	}

	displayName := req.DisplayName
	if displayName == "" {
		displayName = req.Email
	}

	var id string
	err = h.db.QueryRow(context.Background(),
		`INSERT INTO accounts (user_id, provider, email, display_name, imap_host, imap_port, imap_tls,
		                       smtp_host, smtp_port, smtp_tls, username, password_encrypted)
		 VALUES ($1, 'smtp', $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		 ON CONFLICT (user_id, email) DO UPDATE SET
		   imap_host = EXCLUDED.imap_host, imap_port = EXCLUDED.imap_port,
		   smtp_host = EXCLUDED.smtp_host, smtp_port = EXCLUDED.smtp_port,
		   password_encrypted = EXCLUDED.password_encrypted
		 RETURNING id`,
		userID, req.Email, displayName,
		req.IMAPHost, req.IMAPPort, req.IMAPTLS,
		req.SMTPHost, req.SMTPPort, req.SMTPTLS,
		req.Username, encPwd,
	).Scan(&id)
	if err != nil {
		log.Printf("accounts.AddSMTP: insert: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}

	return c.JSON(http.StatusCreated, map[string]string{"id": id})
}

// Sync handles POST /api/accounts/:id/sync — triggers an immediate IMAP sync
// for the specified account, which must belong to the authenticated user.
func (h *AccountsHandler) Sync(c echo.Context) error {
	userID := internauth.GetUserID(c)
	accountID := c.Param("id")

	var acc models.Account
	err := h.db.QueryRow(context.Background(),
		`SELECT id, user_id, provider, email, display_name,
		        imap_host, imap_port, imap_tls,
		        smtp_host, smtp_port, smtp_tls,
		        username, password_encrypted,
		        is_active, last_synced_at, created_at
		 FROM accounts
		 WHERE id = $1 AND user_id = $2 AND is_active = true`,
		accountID, userID,
	).Scan(
		&acc.ID, &acc.UserID, &acc.Provider, &acc.Email, &acc.DisplayName,
		&acc.IMAPHost, &acc.IMAPPort, &acc.IMAPTLS,
		&acc.SMTPHost, &acc.SMTPPort, &acc.SMTPTLS,
		&acc.Username, &acc.PasswordEncrypted,
		&acc.IsActive, &acc.LastSyncedAt, &acc.CreatedAt,
	)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "account not found")
	}

	syncer := internalsync.NewSyncer(h.db, h.cfg)
	n, err := syncer.SyncAccount(c.Request().Context(), acc)
	if err != nil {
		log.Printf("accounts.Sync: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "sync failed")
	}

	return c.JSON(http.StatusOK, map[string]int{"synced": n})
}

func (h *AccountsHandler) Delete(c echo.Context) error {
	userID := internauth.GetUserID(c)
	accountID := c.Param("id")
	_, err := h.db.Exec(context.Background(),
		`UPDATE accounts SET is_active = false WHERE id = $1 AND user_id = $2`,
		accountID, userID)
	if err != nil {
		log.Printf("accounts.Delete: exec: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
	return c.NoContent(http.StatusNoContent)
}
