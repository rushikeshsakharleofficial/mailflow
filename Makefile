.PHONY: up down dev build logs ps shell-backend shell-db migrate setup

setup:
	cp -n .env.example .env && echo "Created .env — fill in OAuth credentials before starting"

up:
	docker compose up -d

down:
	docker compose down

dev:
	docker compose -f docker-compose.yml -f docker-compose.dev.yml up

build:
	docker compose build --no-cache

logs:
	docker compose logs -f

ps:
	docker compose ps

shell-backend:
	docker compose exec backend sh

shell-db:
	docker compose exec postgres psql -U $${POSTGRES_USER:-mailflow} -d $${POSTGRES_DB:-mailflow}

migrate:
	docker compose exec backend ./mailflow-server -migrate

# Local dev without Docker
dev-backend:
	cd backend && go run .

dev-frontend:
	cd frontend && npm run dev
