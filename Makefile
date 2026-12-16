# ── Конфигурация ────────────────────────────────────────────
ENV_FILE       := infra/.env
COMPOSE        := docker compose -f infra/docker-compose.yml
MIGRATE_IMAGE  := migrate/migrate:v4.18.1
SERVICES       := auth #profile

ifeq ($(wildcard $(ENV_FILE)),)
$(error Missing $(ENV_FILE). Copy infra/.env.example to infra/.env and fill it in)
endif

include $(ENV_FILE)

# DSN внутри Compose-сети.
DB_auth    := postgres://$(POSTGRES_AUTH_USER):$(POSTGRES_AUTH_PASSWORD)@postgres-auth:5432/$(POSTGRES_AUTH_DB)?sslmode=disable
DB_profile := postgres://$(POSTGRES_PROFILE_USER):$(POSTGRES_PROFILE_PASSWORD)@postgres-profile:5432/$(POSTGRES_PROFILE_DB)?sslmode=disable

# ── Инфраструктура ──────────────────────────────────────────
.PHONY: up down restart logs ps config run-auth

up:
	$(COMPOSE) up -d

down:
	$(COMPOSE) down

restart:
	$(COMPOSE) restart

logs:
	$(COMPOSE) logs -f

ps:
	$(COMPOSE) ps

config:
	$(COMPOSE) config

# Запуск auth локально, подключение к PostgreSQL через localhost.
run-auth:
	@set -a; . infra/.env; set +a; cd services/auth && go run ./cmd/auth

# ── Миграции ─────────────────────────────────────────────────
# Примеры:
#   make migrate-create svc=auth seq=init
#   make migrate-up svc=auth
#   make migrate-down svc=auth count=1
#   make migrate-version svc=auth
#   make migrate-force svc=auth version=1
#   make migrate-up-all

.PHONY: migrate-create migrate-up migrate-down migrate-version migrate-force migrate-up-all

migrate-create:
	@if [ -z "$(svc)" ] || [ -z "$(seq)" ]; then \
		echo "Usage: make migrate-create svc=<service> seq=<name>"; exit 1; \
	fi
	@test -d services/$(svc) || { echo "Unknown service: $(svc)"; exit 1; }
	@mkdir -p services/$(svc)/migrations
	@docker run --rm \
		--user "$$(id -u):$$(id -g)" \
		-v "$(CURDIR)/services/$(svc)/migrations:/migrations" \
		$(MIGRATE_IMAGE) create -ext sql -dir /migrations -seq "$(seq)"

migrate-up:
	@if [ -z "$(svc)" ]; then echo "Usage: make migrate-up svc=<service>"; exit 1; fi
	@$(COMPOSE) run --rm \
		-v "$(CURDIR)/services/$(svc)/migrations:/migrations:ro" \
		migrate \
		-path /migrations \
		-database "$(DB_$(svc))" \
		up

migrate-down:
	@if [ -z "$(svc)" ]; then echo "Usage: make migrate-down svc=<service> count=<N>"; exit 1; fi
	@$(COMPOSE) run --rm \
		-v "$(CURDIR)/services/$(svc)/migrations:/migrations:ro" \
		migrate \
		-path /migrations \
		-database "$(DB_$(svc))" \
		down $(or $(count),1)

migrate-version:
	@if [ -z "$(svc)" ]; then echo "Usage: make migrate-version svc=<service>"; exit 1; fi
	@$(COMPOSE) run --rm \
		-v "$(CURDIR)/services/$(svc)/migrations:/migrations:ro" \
		migrate \
		-path /migrations \
		-database "$(DB_$(svc))" \
		version

migrate-force:
	@if [ -z "$(svc)" ] || [ -z "$(version)" ]; then \
		echo "Usage: make migrate-force svc=<service> version=<N>"; exit 1; \
	fi
	@$(COMPOSE) run --rm \
		-v "$(CURDIR)/services/$(svc)/migrations:/migrations:ro" \
		migrate \
		-path /migrations \
		-database "$(DB_$(svc))" \
		force "$(version)"

migrate-up-all:
	@for svc in $(SERVICES); do \
		echo "▶ migrating $$svc"; \
		$(MAKE) migrate-up svc=$$svc || exit 1; \
	done