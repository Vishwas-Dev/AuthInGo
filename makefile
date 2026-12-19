# Load environment variables from .env
include .env
export

# MySQL database connection URL
DB_URL := $(DATABASE_URL)

# Directory where Goose migration files are stored
MIGRATIONS_DIR := "db/migrations"


# Apply all pending migrations (create/update database tables)
# Command: make migrate-up
migrate-up:
	@goose -dir $(MIGRATIONS_DIR) mysql $(DB_URL) up


# Roll back the most recently applied migration
# Command: make migrate-down
migrate-down:
	@goose -dir $(MIGRATIONS_DIR) mysql $(DB_URL) down


# Display migration status (applied and pending migrations)
# Command: make migrate-status
migrate-status:
	@goose -dir $(MIGRATIONS_DIR) mysql $(DB_URL) status


# Create a new SQL migration file
# Command: make migrate-create name=add_user_profile
migrate-create:
	@goose -dir $(MIGRATIONS_DIR) create $(name) sql
