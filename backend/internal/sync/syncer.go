package sync

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"mailflow/internal/auth"
	"mailflow/internal/config"
	"mailflow/internal/imap"
	"mailflow/internal/models"
)

type Syncer struct {
	db  *pgxpool.Pool
	cfg *config.Config
}

func NewSyncer(db *pgxpool.Pool, cfg *config.Config) *Syncer {
	return &Syncer{db: db, cfg: cfg}
}

// foldersToSync are the standard IMAP folders we sync on every cycle.
var foldersToSync = []string{"INBOX", "Sent", "Drafts", "Trash"}

// SyncAccount connects to the IMAP server for the given account, fetches all
// emails from each standard folder, and upserts them into the emails table.
// It returns the total number of emails successfully upserted.
func (s *Syncer) SyncAccount(ctx context.Context, account models.Account) (int, error) {
	if account.IMAPHost == nil || account.IMAPPort == nil {
		return 0, nil // nothing to sync — no IMAP config
	}
	if account.PasswordEncrypted == nil || account.Username == nil {
		return 0, nil
	}

	password, err := auth.Decrypt(*account.PasswordEncrypted, s.cfg.AESKey)
	if err != nil {
		return 0, err
	}

	client, err := imap.Dial(*account.IMAPHost, *account.IMAPPort, account.IMAPTLS)
	if err != nil {
		return 0, err
	}
	defer client.Close()

	if err := client.Login(*account.Username, password); err != nil {
		return 0, err
	}

	total := 0
	for _, folder := range foldersToSync {
		emails, err := client.FetchEmails(ctx, folder, 1)
		if err != nil {
			log.Printf("sync: account %s folder %s: fetch: %v", account.ID, folder, err)
			continue
		}

		for _, e := range emails {
			n, err := s.upsertEmail(ctx, account.ID, folder, e)
			if err != nil {
				log.Printf("sync: account %s folder %s uid %d: upsert: %v", account.ID, folder, e.UID, err)
				continue
			}
			total += n
		}
	}

	// Update last_synced_at
	_, _ = s.db.Exec(ctx,
		`UPDATE accounts SET last_synced_at = NOW() WHERE id = $1`, account.ID)

	return total, nil
}

// upsertEmail inserts one fetched email into the database. It returns 1 if a
// new row was inserted, 0 if it already existed (DO NOTHING).
func (s *Syncer) upsertEmail(ctx context.Context, accountID, folder string, e imap.FetchedEmail) (int, error) {
	preview := e.BodyText
	if len([]rune(preview)) > 200 {
		runes := []rune(preview)
		preview = string(runes[:200])
	}

	toJSON, err := json.Marshal(addrPairsToModels(e.To))
	if err != nil {
		return 0, err
	}
	ccJSON, err := json.Marshal(addrPairsToModels(e.CC))
	if err != nil {
		return 0, err
	}

	var sentAt *time.Time
	now := time.Now().UTC()
	sentAt = &now

	tag, err := s.db.Exec(ctx,
		`INSERT INTO emails (
			account_id, uid, message_id, folder,
			from_name, from_address,
			to_addresses, cc_addresses, bcc_addresses,
			subject, preview, body_text, body_html,
			is_read, sent_at
		) VALUES (
			$1, $2, $3, $4,
			$5, $6,
			$7, $8, '[]',
			$9, $10, $11, '',
			false, $12
		)
		ON CONFLICT (account_id, uid, folder) DO NOTHING`,
		accountID, int64(e.UID), e.MessageID, folder,
		e.FromName, e.FromAddress,
		toJSON, ccJSON,
		e.Subject, preview, e.BodyText,
		sentAt,
	)
	if err != nil {
		return 0, err
	}
	if tag.RowsAffected() == 0 {
		return 0, nil
	}
	return 1, nil
}

// SyncAll fetches all SMTP accounts and calls SyncAccount for each.
func (s *Syncer) SyncAll(ctx context.Context) error {
	rows, err := s.db.Query(ctx,
		`SELECT id, user_id, provider, email, display_name,
		        imap_host, imap_port, imap_tls,
		        smtp_host, smtp_port, smtp_tls,
		        username, password_encrypted,
		        is_active, last_synced_at, created_at
		 FROM accounts
		 WHERE provider = 'smtp' AND is_active = true`)
	if err != nil {
		return err
	}
	defer rows.Close()

	var accounts []models.Account
	for rows.Next() {
		var a models.Account
		if err := rows.Scan(
			&a.ID, &a.UserID, &a.Provider, &a.Email, &a.DisplayName,
			&a.IMAPHost, &a.IMAPPort, &a.IMAPTLS,
			&a.SMTPHost, &a.SMTPPort, &a.SMTPTLS,
			&a.Username, &a.PasswordEncrypted,
			&a.IsActive, &a.LastSyncedAt, &a.CreatedAt,
		); err != nil {
			log.Printf("syncAll: scan account: %v", err)
			continue
		}
		accounts = append(accounts, a)
	}
	rows.Close()

	for _, acc := range accounts {
		n, err := s.SyncAccount(ctx, acc)
		if err != nil {
			log.Printf("syncAll: account %s (%s): %v", acc.ID, acc.Email, err)
			continue
		}
		if n > 0 {
			log.Printf("syncAll: account %s (%s): synced %d new emails", acc.ID, acc.Email, n)
		}
	}
	return nil
}

// addrPairsToModels converts imap.AddrPair slice to models.Address slice for JSON marshalling.
func addrPairsToModels(pairs []imap.AddrPair) []models.Address {
	if pairs == nil {
		return []models.Address{}
	}
	out := make([]models.Address, len(pairs))
	for i, p := range pairs {
		out[i] = models.Address{Name: p.Name, Address: p.Address}
	}
	return out
}
