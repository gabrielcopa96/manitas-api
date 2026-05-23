# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Run development server
go run ./cmd/api

# Build binary
go build -o bin/api ./cmd/api

# Run tests
go test ./...

# Run a single package's tests
go test ./internal/handler/...

# Lint / vet
go vet ./...

# Tidy dependencies
go mod tidy
```

## Architecture

This is a **Go REST API** using **Gin** as the HTTP framework.

**Entry point:** `cmd/api/main.go` — initializes the Gin router, registers routes, and starts the server on `PORT` (default 3000).

**Core pattern:** Business logic lives in `internal/`, organized by domain. Each subdirectory typically holds handlers (HTTP layer) and, as the project grows, services (business logic) and repositories (data access). Nothing inside `internal/` is importable from outside the module.

**Adding a new feature:**
1. Create `internal/<domain>/handler.go` with Gin handler functions.
2. Register its routes in `cmd/api/main.go` (or extract to a `router` package when routes grow).

## Conventions

- Module path: `github.com/gabrielcopa96/manitas-api`
- Go 1.25
- Handlers receive `*gin.Context` and respond via `c.JSON(...)` — no raw `http.ResponseWriter`
- Environment config via `os.Getenv`; no config library unless complexity warrants it
