APP_NAME := bankapi
GO := go
MIGRATION_FILE := migrations/001_init.sql
DATABASE_URL ?= postgres://bankapi:bankapi@localhost:5432/bankapi?sslmode=disable
JWT_SECRET ?= super-secret-key
HMAC_SECRET ?= another-secret-key
HTTP_ADDR ?= :8080
LOG_LEVEL ?= info
CBR_ENDPOINT ?= https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx
SMTP_HOST ?=
SMTP_PORT ?= 587
SMTP_USER ?=
SMTP_PASS ?=
MAIL_FROM ?=
PGP_KEY ?=

.PHONY: help run build test fmt tidy migrate-up docker-build docker-up docker-down clean

help:
	@echo "Available targets:"
	@echo "  make run         - run the API locally"
	@echo "  make build       - build the API binary"
	@echo "  make test        - run Go tests"
	@echo "  make fmt         - format Go files"
	@echo "  make tidy        - tidy Go modules"
	@echo "  make migrate-up  - apply initial SQL migration to DATABASE_URL"
	@echo "  make docker-build- build Docker image"
	@echo "  make docker-up   - start API and PostgreSQL with Docker Compose"
	@echo "  make docker-down - stop Docker Compose stack"
	@echo "  make clean       - remove local build artifacts"

run:
	DATABASE_URL="$(DATABASE_URL)" \
	JWT_SECRET="$(JWT_SECRET)" \
	HMAC_SECRET="$(HMAC_SECRET)" \
	HTTP_ADDR="$(HTTP_ADDR)" \
	LOG_LEVEL="$(LOG_LEVEL)" \
	CBR_ENDPOINT="$(CBR_ENDPOINT)" \
	SMTP_HOST="$(SMTP_HOST)" \
	SMTP_PORT="$(SMTP_PORT)" \
	SMTP_USER="$(SMTP_USER)" \
	SMTP_PASS="$(SMTP_PASS)" \
	MAIL_FROM="$(MAIL_FROM)" \
	PGP_KEY="$(PGP_KEY)" \
	$(GO) run ./cmd/api

build:
	CGO_ENABLED=0 $(GO) build -o bin/$(APP_NAME) ./cmd/api

test:
	GOCACHE="$${GOCACHE:-/tmp/gocache}" $(GO) test ./...

fmt:
	$(GO) fmt ./...

tidy:
	$(GO) mod tidy

migrate-up:
	psql "$(DATABASE_URL)" -f "$(MIGRATION_FILE)"

docker-build:
	docker build -t $(APP_NAME) .

docker-up:
	docker compose up --build

docker-down:
	docker compose down

clean:
	rm -rf bin

