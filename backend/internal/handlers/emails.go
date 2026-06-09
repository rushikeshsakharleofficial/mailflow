package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	internauth "mailflow/internal/auth"
	"mailflow/internal/config"
	"mailflow/internal/models"
	"mailflow/internal/smtp"
)

type EmailsHandler struct {
	db  *pgxpool.Pool
	cfg *config.Config
}

func NewEmailsHandler(db *pgxpool.Pool, cfg *config.Config) *EmailsHandler {
	return &EmailsHandler{db: db, cfg: cfg}
}

func (h *EmailsHandler) List(c echo.Context) error {
	userID := internauth.GetUserID(c)
	folder := c.QueryParam("folder")
	if folder == "" {
		folder = "INBOX"
	}
	accountID := c.QueryParam("account_id")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}
	perPage := 50
	offset := (page - 1) * perPage

	query := `
		SELECT e.id, e.account_id, e.uid, e.message_id, e.folder,
		       e.from_name, e.from_address, e.to_addresses, e.cc_addresses,
		       e.subject, e.preview, e.is_read, e.is_starred, e.labels,
		       e.attachments, e.sent_at, e.created_at
		FROM emails e
		JOIN accounts a ON a.id = e.account_id
		WHERE a.user_id = $1 AND e.folder = $2 AND NOT e.is_deleted`

	args := []any{userID, folder}
	argN := 3

	if accountID != "" {
		query += ` AND e.account_id = $` + strconv.Itoa(argN)
		args = append(args, accountID)
		argN++
	}
	if c.QueryParam("unread") == "true" {
		query += ` AND NOT e.is_read`
	}
	if c.QueryParam("starred") == "true" {
		query += ` AND e.is_starred`
	}

	var total int
	_ = h.db.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM (`+query+`) t`, args...).Scan(&total)

	query += ` ORDER BY e.sent_at DESC NULLS LAST LIMIT $` + strconv.Itoa(argN) + ` OFFSET $` + strconv.Itoa(argN+1)
	args = append(args, perPage, offset)

	rows, err := h.db.Query(context.Background(), query, args...)
	if err != nil {
		log.Printf("emails.List: query: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
	defer rows.Close()

	emails := make([]models.Email, 0)
	for rows.Next() {
		var e models.Email
		var toJSON, ccJSON, labelsJSON, attachJSON []byte
		err := rows.Scan(&e.ID, &e.AccountID, &e.UID, &e.MessageID, &e.Folder,
			&e.FromName, &e.FromAddress, &toJSON, &ccJSON,
			&e.Subject, &e.Preview, &e.IsRead, &e.IsStarred, &labelsJSON,
			&attachJSON, &e.SentAt, &e.CreatedAt)
		if err != nil {
			continue
		}
		json.Unmarshal(toJSON, &e.To)
		json.Unmarshal(ccJSON, &e.CC)
		json.Unmarshal(labelsJSON, &e.Labels)
		json.Unmarshal(attachJSON, &e.Attachments)
		emails = append(emails, e)
	}

	return c.JSON(http.StatusOK, map[string]any{
		"emails": emails,
		"total":  total,
		"page":   page,
		"pages":  (total + perPage - 1) / perPage,
	})
}

func (h *EmailsHandler) Get(c echo.Context) error {
	userID := internauth.GetUserID(c)
	id := c.Param("id")
	var e models.Email
	var toJSON, ccJSON, bccJSON, labelsJSON, attachJSON []byte
	err := h.db.QueryRow(context.Background(),
		`SELECT e.id, e.account_id, e.uid, e.message_id, e.folder,
		        e.from_name, e.from_address, e.to_addresses, e.cc_addresses, e.bcc_addresses,
		        e.subject, e.preview, e.body_text, e.body_html,
		        e.is_read, e.is_starred, e.labels, e.attachments, e.sent_at, e.created_at
		 FROM emails e JOIN accounts a ON a.id = e.account_id
		 WHERE e.id = $1 AND a.user_id = $2`,
		id, userID,
	).Scan(&e.ID, &e.AccountID, &e.UID, &e.MessageID, &e.Folder,
		&e.FromName, &e.FromAddress, &toJSON, &ccJSON, &bccJSON,
		&e.Subject, &e.Preview, &e.BodyText, &e.BodyHTML,
		&e.IsRead, &e.IsStarred, &labelsJSON, &attachJSON, &e.SentAt, &e.CreatedAt)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "email not found")
	}
	json.Unmarshal(toJSON, &e.To)
	json.Unmarshal(ccJSON, &e.CC)
	json.Unmarshal(bccJSON, &e.BCC)
	json.Unmarshal(labelsJSON, &e.Labels)
	json.Unmarshal(attachJSON, &e.Attachments)

	// Mark as read
	h.db.Exec(context.Background(), `UPDATE emails SET is_read = true WHERE id = $1`, id)

	return c.JSON(http.StatusOK, e)
}

func (h *EmailsHandler) Send(c echo.Context) error {
	userID := internauth.GetUserID(c)
	var payload models.SendPayload
	if err := c.Bind(&payload); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := c.Validate(payload); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	// Load account
	var acc models.Account
	var encPwd, username *string
	err := h.db.QueryRow(context.Background(),
		`SELECT smtp_host, smtp_port, smtp_tls, email, username, password_encrypted
		 FROM accounts WHERE id = $1 AND user_id = $2`,
		payload.AccountID, userID,
	).Scan(&acc.SMTPHost, &acc.SMTPPort, &acc.SMTPTLS, &acc.Email, &username, &encPwd)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "account not found")
	}

	var pwd string
	if encPwd != nil {
		pwd, err = internauth.Decrypt(*encPwd, h.cfg.AESKey)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "decrypt error")
		}
	}
	user := ""
	if username != nil {
		user = *username
	}

	host := ""
	port := 587
	if acc.SMTPHost != nil {
		host = *acc.SMTPHost
	}
	if acc.SMTPPort != nil {
		port = *acc.SMTPPort
	}

	sender := smtp.New(host, port, user, pwd, acc.SMTPTLS)
	if err := sender.Send(acc.Email, payload); err != nil {
		log.Printf("emails.Send: smtp send: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "send failed")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "sent"})
}

func (h *EmailsHandler) MarkRead(c echo.Context) error {
	userID := internauth.GetUserID(c)
	id := c.Param("id")
	var req struct {
		Read bool `json:"read"`
	}
	c.Bind(&req)
	_, err := h.db.Exec(context.Background(),
		`UPDATE emails e SET is_read = $1
		 FROM accounts a WHERE e.id = $2 AND a.id = e.account_id AND a.user_id = $3`,
		req.Read, id, userID)
	if err != nil {
		log.Printf("emails.MarkRead: exec: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *EmailsHandler) Star(c echo.Context) error {
	userID := internauth.GetUserID(c)
	id := c.Param("id")
	var req struct {
		Starred bool `json:"starred"`
	}
	c.Bind(&req)
	_, err := h.db.Exec(context.Background(),
		`UPDATE emails e SET is_starred = $1
		 FROM accounts a WHERE e.id = $2 AND a.id = e.account_id AND a.user_id = $3`,
		req.Starred, id, userID)
	if err != nil {
		log.Printf("emails.Star: exec: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *EmailsHandler) Delete(c echo.Context) error {
	userID := internauth.GetUserID(c)
	id := c.Param("id")
	_, err := h.db.Exec(context.Background(),
		`UPDATE emails e SET is_deleted = true, folder = 'Trash'
		 FROM accounts a WHERE e.id = $1 AND a.id = e.account_id AND a.user_id = $2`,
		id, userID)
	if err != nil {
		log.Printf("emails.Delete: exec: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *EmailsHandler) Search(c echo.Context) error {
	userID := internauth.GetUserID(c)
	q := c.QueryParam("q")
	if q == "" {
		return c.JSON(http.StatusOK, map[string]any{"emails": []any{}})
	}
	rows, err := h.db.Query(context.Background(),
		`SELECT e.id, e.account_id, e.folder, e.from_name, e.from_address,
		        e.subject, e.preview, e.is_read, e.is_starred, e.sent_at
		 FROM emails e JOIN accounts a ON a.id = e.account_id
		 WHERE a.user_id = $1 AND NOT e.is_deleted
		   AND to_tsvector('english', coalesce(e.subject,'') || ' ' || coalesce(e.from_name,'') || ' ' || coalesce(e.preview,''))
		       @@ plainto_tsquery('english', $2)
		 ORDER BY e.sent_at DESC LIMIT 50`,
		userID, q)
	if err != nil {
		log.Printf("emails.Search: query: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
	defer rows.Close()
	emails := make([]models.Email, 0)
	for rows.Next() {
		var e models.Email
		rows.Scan(&e.ID, &e.AccountID, &e.Folder, &e.FromName, &e.FromAddress,
			&e.Subject, &e.Preview, &e.IsRead, &e.IsStarred, &e.SentAt)
		emails = append(emails, e)
	}
	return c.JSON(http.StatusOK, map[string]any{"emails": emails})
}
