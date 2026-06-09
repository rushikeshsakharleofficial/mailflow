# MailFlow

A production-ready, self-hosted multi-account email client supporting Gmail (OAuth2), Microsoft Outlook (OAuth2), Zoho Mail (OAuth2), and any local IMAP/SMTP server.

## Architecture

```
┌──────────┐    ┌────────────┐    ┌──────────┐
│  Nginx   │───▶│  SvelteKit │    │  Go API  │
│ :80/:443 │    │  :3000     │    │  :8080   │
└──────────┘    └────────────┘    └──────────┘
      │                                │
      └────────── /api/* ─────────────▶│
      └────────── /ws  ─────────────▶ WebSocket
                                       │
                               ┌───────┴───────┐
                           PostgreSQL        Redis
                            :5432            :6379
```

## Quick Start

### Prerequisites
- Docker & Docker Compose v2
- OAuth credentials (optional — local SMTP works without them)

### 1. Clone & configure

```bash
git clone <repo> mailflow && cd mailflow
make setup          # copies .env.example → .env
```

Edit `.env` and fill in at minimum:
- `JWT_SECRET` — generate with `openssl rand -hex 32`
- `AES_ENCRYPTION_KEY` — generate with `openssl rand -hex 32`
- OAuth credentials for whichever providers you want

### 2. Start

```bash
make up             # docker compose up -d
```

App is now at **http://localhost**

### 3. First login

Either:
- Create a local account via the Register form
- Click "Continue with Google/Microsoft/Zoho" (requires OAuth credentials)
- Click "Add Local SMTP" to configure an IMAP/SMTP account

---

## Getting OAuth Credentials

### Google Gmail
1. Go to [Google Cloud Console](https://console.cloud.google.com/apis/credentials)
2. Create OAuth 2.0 Client ID (Web Application)
3. Add authorized redirect URI: `http://localhost/api/auth/google/callback`
4. Enable Gmail API

### Microsoft Outlook
1. Go to [Azure App Registrations](https://portal.azure.com/#blade/Microsoft_AAD_RegisteredApps)
2. New registration → Web → redirect URI: `http://localhost/api/auth/outlook/callback`
3. Add IMAP.AccessAsUser.All and SMTP.Send permissions

### Zoho Mail
1. Go to [Zoho API Console](https://api-console.zoho.com/)
2. Create Server-based Application
3. Redirect URI: `http://localhost/api/auth/zoho/callback`
4. Scopes: ZohoMail.messages.ALL, ZohoMail.accounts.READ

---

## Local SMTP Setup

For any IMAP/SMTP server (self-hosted Postfix, Mailhog, Dovecot, FastMail, etc.):

| Setting    | Common Values                  |
|------------|-------------------------------|
| IMAP Host  | imap.fastmail.com / localhost  |
| IMAP Port  | 993 (TLS) or 143 (STARTTLS)   |
| SMTP Host  | smtp.fastmail.com / localhost  |
| SMTP Port  | 587 (STARTTLS) or 465 (TLS)   |

---

## Production Deployment

1. **Update domain** in `nginx/nginx.conf` — replace `_` with your domain
2. **Add TLS** — mount Let's Encrypt certs into nginx, or put a load balancer in front
3. **Strong secrets** — regenerate JWT_SECRET and AES_ENCRYPTION_KEY
4. **Update OAuth redirect URLs** to use your real domain
5. **Firewall** — only expose ports 80 and 443 externally

---

## Development

```bash
# Start with file watchers + exposed DB/Redis ports
make dev

# Backend only (requires local Postgres/Redis)
make dev-backend

# Frontend only
make dev-frontend
```

Backend hot-reload uses [Air](https://github.com/air-verse/air).
Frontend uses Vite HMR.

---

## Make targets

| Command          | Description                        |
|------------------|------------------------------------|
| `make up`        | Start all services (detached)      |
| `make down`      | Stop all services                  |
| `make dev`       | Start with dev overrides           |
| `make build`     | Rebuild all images                 |
| `make logs`      | Tail all logs                      |
| `make ps`        | Show container status              |
| `make shell-backend` | Shell into backend container  |
| `make shell-db`  | psql into Postgres                 |
| `make migrate`   | Run DB migrations manually         |

---

## Features

- **Multi-account**: Gmail, Outlook, Zoho, any IMAP/SMTP server
- **OAuth2**: Secure token-based auth for cloud providers
- **Real-time**: WebSocket push for new mail via IMAP IDLE
- **3-panel layout**: macOS Mail-style sidebar + list + reading pane
- **Compose**: Rich text with formatting, attachments, Cc/Bcc
- **Search**: Full-text search across all accounts (PostgreSQL GIN index)
- **Labels & filters**: Organize email with custom labels
- **Keyboard shortcuts**: N=compose, R=reply, #=delete
- **Apple-like UI**: Pure light theme, Inter font, system blue accent
- **Self-hosted**: Full data ownership, Docker Compose deployment
