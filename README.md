# CardPhanton

CardPhanton is a monorepo for managing payment cards and refreshing credit limits from bank email. The active web frontend is **`node_client/`** (React + Vite); the API and Temporal integration are in **`GoServer/`**. `frontend/` contains an older Flutter Web client and is not the active frontend.

## Repository

- `node_client/` — React 18 frontend, SimpleWebAuthn passkey flows, and Vite dev server.
- `GoServer/` — Go 1.26 Gin API, SQLite persistence, WebAuthn authentication, Google OAuth/Gmail integration, and Temporal workflows.
- `GoServer/db/migrations/` — database schema migrations.
- `frontend/` — legacy Flutter Web app; use only when explicitly working on that client.

## Local development

Run the frontend and backend in separate terminals.

```bash
cd GoServer
go run ./cmd/myserver
```

```bash
cd node_client
npm ci
npm run dev
```

The API defaults to `http://localhost:8080`; Vite serves the frontend at `http://localhost:5173` and proxies `/api` requests to the API. For cookie-backed WebAuthn, keep `RP_ID=localhost`, `RP_ORIGIN=http://localhost:5173`, and `CLIENT_ORIGIN=http://localhost:5173` aligned with the browser URL. The server loads local environment values at startup; see [GoServer/README.md](GoServer/README.md) for configuration and optional Temporal/email setup.

## Temporal refresh workflows

Credit-limit refreshes require three running pieces: the Go API, a Temporal server, and the separate Go worker. The API starts workflows; the worker runs their email, LLM, and database activities. This repository has no Docker or Compose setup for Temporal, so start or provision Temporal separately and configure `TEMPORAL_ADDRESS` for both Go processes. Then run the API and worker from `GoServer/` in separate terminals:

```bash
go run ./cmd/myserver
```

```bash
go run ./cmd/worker
```

The worker also needs email-provider and LLM settings. Without a reachable Temporal server, the API can still serve the frontend, but card refresh returns `503` and no refresh workflow runs. See [GoServer/README.md](GoServer/README.md#background-credit-limit-jobs) for provider settings, retry behavior, and workflow details.

## Checks

```bash
cd GoServer && go test ./... && go vet ./...
cd node_client && npm run build
```

The React package does not define lint, type-check, format, or test scripts. See [AGENTS.md](AGENTS.md) for repository conventions and additional commands.
