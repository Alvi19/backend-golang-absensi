# ============================================================
# 🧩 Konfigurasi Aplikasi
# ============================================================

APP_NAME=Backend-Absensi-Test
APP_PORT=8080
APP_ENV=development
JWT_SECRET=supersecretkey123 # Ganti dengan secret key yang lebih aman

# ============================================================
# 🧩 Konfigurasi Database (PostgreSQL)
# ============================================================

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=absensi_test
DB_SSLMODE=disable

DB_URL=postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

# ============================================================
# 🧩 Path & Command
# ============================================================

MIGRATIONS_DIR=./migrations
MIGRATE_CMD=migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)"

# ============================================================
# ⚙️ Command Utama
# ============================================================

## Jalankan semua migration (up)
migrate-up:
	@echo "🚀 Running database migrations..."
	$(MIGRATE_CMD) up

## Rollback 1 langkah (down 1)
migrate-down:
	@echo "↩️ Rolling back one migration..."
	$(MIGRATE_CMD) down 1

## Reset semua migration (drop semua tabel lalu up ulang)
migrate-reset:
	@echo "💣 Resetting database..."
	$(MIGRATE_CMD) drop -f
	$(MIGRATE_CMD) up

## Rollback semua migrasi sampai versi 0
migrate-down-all:
	@echo "⏪ Rolling back ALL migrations to version 0..."
	$(MIGRATE_CMD) down

## Force version (jika database dirty)
# Usage: make migrate-force version=2
migrate-force:
	$(MIGRATE_CMD) force $(version)

## Buat migration baru
# Usage: make migrate-create name=create_users_table
migrate-create:
	@migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(name)

# ============================================================
# 🚀 Jalankan Aplikasi
# ============================================================

## Jalankan server tanpa migrasi
run:
	@echo "🚀 Starting $(APP_NAME) (NO MIGRATION)..."
	@APP_NAME=$(APP_NAME) \
	APP_ENV=$(APP_ENV) \
	APP_PORT=$(APP_PORT) \
	DB_HOST=$(DB_HOST) \
	DB_PORT=$(DB_PORT) \
	DB_USER=$(DB_USER) \
	DB_PASSWORD=$(DB_PASSWORD) \
	DB_NAME=$(DB_NAME) \
	DB_SSLMODE=$(DB_SSLMODE) \
	JWT_SECRET=$(JWT_SECRET) \
	go run ./cmd/server

## Jalankan migrasi SQL + server
run-migrate:
	@echo "🚀 Running SQL migrations then starting $(APP_NAME)..."
	@$(MIGRATE_CMD) up
	@APP_NAME=$(APP_NAME) \
	APP_ENV=$(APP_ENV) \
	APP_PORT=$(APP_PORT) \
	DB_HOST=$(DB_HOST) \
	DB_PORT=$(DB_PORT) \
	DB_USER=$(DB_USER) \
	DB_PASSWORD=$(DB_PASSWORD) \
	DB_NAME=$(DB_NAME) \
	DB_SSLMODE=$(DB_SSLMODE) \
	JWT_SECRET=$(JWT_SECRET) \
	go run ./cmd/server

# ============================================================
# 🧰 Utilitas
# ============================================================

build:
	@echo "📦 Building binary..."
	@go build -o bin/absensi-api ./cmd/server

tidy:
	@echo "🧹 Tidying up Go modules..."
	@go mod tidy

swagger-gen:
	@echo "📚 Generating Swagger documentation..."
	@swag init -g cmd/server/main.go -o docs

.PHONY: migrate-up migrate-down migrate-down-all migrate-reset migrate-create migrate-force run run-migrate build tidy swagger-gen
