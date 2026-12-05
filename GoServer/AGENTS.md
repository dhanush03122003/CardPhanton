# Backend Instructions

## Tech Stack
- Go 1.26; Gin HTTP; `go-webauthn`; JWT v5; Google OAuth2 and Gmail API; Temporal Go SDK; SQLite through `modernc.org/sqlite`; IMAP via `emersion/go-imap` and `go-message`.

## Commands
Run from `GoServer/`:

| Purpose | Command |
| --- | --- |
| API development server | `go run ./cmd/myserver` |
| Standalone Temporal worker | `go run ./cmd/worker` |
| Build/type-check all packages | `go build ./...` |
| Lint/static analysis | `go vet ./...` |
| Format Go source files | `gofmt -w $(find . -name '*.go' -not -path './vendor/*')` |
| Tests | `go test ./...` |

`go test ./...` currently succeeds, but packages report no test files.

## Local Conventions
- Entrypoints are in `cmd/myserver/` and `cmd/worker/`; domain code and HTTP handlers are grouped under `internal/<domain>/`.
- Keep handlers focused on HTTP binding/status/serialization, service methods on business rules, and repositories on SQLite access. Use `apierrors` for structured HTTP problems and domain errors for service failures.
- Routes are mounted under `/api`; protected groups use JWT middleware, with `AdminOnly` for privileged operations. Browser auth is cookie-based and CORS allows credentials for configured origins.
- Database is SQLite despite the legacy `DATABASE_URL` name. Schema is in `db/migrations/`; startup compatibility alterations are applied in `internal/db/postgres.go`. Do not edit existing migration files.
- Temporal workflows in `internal/jobs/temporal/` orchestrate retryable activities; email, LLM, and persistence integrations are injected through interfaces. Keep workflow code deterministic and external I/O inside activities.
- Match Go package/file naming and run `gofmt` on changed files.

## Verification
- After backend changes, run `go vet ./...`, `go build ./...`, and `go test ./...`; run `gofmt` on modified Go files.
- Add package tests as `*_test.go` when changing behavior. Report that the current suite has no test files where applicable.
