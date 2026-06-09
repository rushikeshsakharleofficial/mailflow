package models

import "time"

type User struct {
	ID           string    `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	Name         string    `json:"name" db:"name"`
	PasswordHash *string   `json:"-" db:"password_hash"`
	CreatedAt    time.Time `json:"createdAt" db:"created_at"`
}

type Account struct {
	ID               string     `json:"id" db:"id"`
	UserID           string     `json:"userId" db:"user_id"`
	Provider         string     `json:"provider" db:"provider"`
	Email            string     `json:"email" db:"email"`
	DisplayName      string     `json:"displayName" db:"display_name"`
	AccessToken      *string    `json:"-" db:"access_token"`
	RefreshToken     *string    `json:"-" db:"refresh_token"`
	TokenExpiry      *time.Time `json:"-" db:"token_expiry"`
	IMAPHost         *string    `json:"imapHost,omitempty" db:"imap_host"`
	IMAPPort         *int       `json:"imapPort,omitempty" db:"imap_port"`
	IMAPTLS          bool       `json:"imapTls" db:"imap_tls"`
	SMTPHost         *string    `json:"smtpHost,omitempty" db:"smtp_host"`
	SMTPPort         *int       `json:"smtpPort,omitempty" db:"smtp_port"`
	SMTPTLS          bool       `json:"smtpTls" db:"smtp_tls"`
	Username         *string    `json:"-" db:"username"`
	PasswordEncrypted *string   `json:"-" db:"password_encrypted"`
	IsActive         bool       `json:"isActive" db:"is_active"`
	LastSyncedAt     *time.Time `json:"lastSyncedAt" db:"last_synced_at"`
	CreatedAt        time.Time  `json:"createdAt" db:"created_at"`
}

type Address struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

type Attachment struct {
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
	MimeType string `json:"mimeType"`
	URL      string `json:"url,omitempty"`
}

type Email struct {
	ID          string       `json:"id" db:"id"`
	AccountID   string       `json:"accountId" db:"account_id"`
	UID         int64        `json:"uid" db:"uid"`
	MessageID   string       `json:"messageId" db:"message_id"`
	Folder      string       `json:"folder" db:"folder"`
	FromName    string       `json:"fromName" db:"from_name"`
	FromAddress string       `json:"fromAddress" db:"from_address"`
	To          []Address    `json:"toAddresses"`
	CC          []Address    `json:"ccAddresses"`
	BCC         []Address    `json:"bccAddresses"`
	Subject     string       `json:"subject" db:"subject"`
	Preview     string       `json:"preview" db:"preview"`
	BodyText    string       `json:"bodyText" db:"body_text"`
	BodyHTML    string       `json:"bodyHtml" db:"body_html"`
	IsRead      bool         `json:"isRead" db:"is_read"`
	IsStarred   bool         `json:"isStarred" db:"is_starred"`
	IsDeleted   bool         `json:"isDeleted" db:"is_deleted"`
	Labels      []string     `json:"labels" db:"labels"`
	Attachments []Attachment `json:"attachments"`
	SentAt      *time.Time   `json:"sentAt" db:"sent_at"`
	CreatedAt   time.Time    `json:"createdAt" db:"created_at"`
}

type SendPayload struct {
	AccountID string    `json:"accountId" validate:"required"`
	To        []Address `json:"to" validate:"required,min=1"`
	CC        []Address `json:"cc"`
	BCC       []Address `json:"bcc"`
	Subject   string    `json:"subject" validate:"required"`
	BodyText  string    `json:"bodyText"`
	BodyHTML  string    `json:"bodyHtml"`
	InReplyTo string    `json:"inReplyTo"`
}

type WSMessage struct {
	Type    string `json:"type"`
	Payload any    `json:"payload"`
}
