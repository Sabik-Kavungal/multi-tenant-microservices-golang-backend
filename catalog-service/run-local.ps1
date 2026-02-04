# Run catalog-service locally (no Docker)
# Set DATABASE_URL to your Postgres. Default: Postgres on 5433 (docker-compose).

$env:DATABASE_URL = "postgres://postgres:postgres@localhost:5433/saas_db?sslmode=disable"
$env:PORT = "8083"
$env:ENVIRONMENT = "development"

go run .
