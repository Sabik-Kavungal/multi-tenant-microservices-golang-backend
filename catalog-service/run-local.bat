@echo off
cd /d "%~dp0"
set DATABASE_URL=postgres://postgres:postgres@localhost:5433/saas_db?sslmode=disable
set PORT=8083
set ENVIRONMENT=development
go run .
