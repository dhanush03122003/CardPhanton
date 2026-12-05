# Monorepo Instructions

## Monorepo Map
- Active frontend: `node_client/` (React/Vite; entry `src/main.jsx`; routes in `src/App.jsx`). New UI code belongs in `node_client/src/`.
- Backend: `GoServer/` (Go/Gin; API entry `cmd/myserver`; standalone Temporal worker `cmd/worker`). New backend code belongs in `GoServer/internal/<domain>/`.
- Legacy Flutter app: `frontend/`. It is not the active frontend; touch it only when explicitly requested.
- API contracts are JSON defined in backend request/response structs and consumed directly by `node_client/src/`. There is no shared types/schema package or generated client.
- SQL schema: `GoServer/db/migrations/001_init.sql`; startup compatibility changes are in `GoServer/internal/db/postgres.go`.
- Infra/Docker/CI: no Dockerfile, Compose file, or CI workflow is present. Root configuration includes `.gitignore`; frontend tool configuration is `node_client/vite.config.js`, `tailwind.config.js`, `postcss.config.js`; backend module manifest is `GoServer/go.mod`.

## Cross-Stack Rules
- Browser calls use `/api/...` and `node_client/vite.config.js` proxies `/api` to `http://localhost:8080`. Vite listens on `http://localhost:5173`.
- The Go API defaults to port `8080`; CORS `CLIENT_ORIGIN` and WebAuthn `RP_ORIGIN` must match the browser origin (`http://localhost:5173` locally), and `RP_ID` must match its host (`localhost`).
- Authentication uses WebAuthn challenge and auth cookies (`webauthn_session`, `auth_token`). Frontend requests include credentials; do not add client-side token persistence. The credential payload is sent as `verification`.
- Contract fields are maintained manually across Go JSON tags and React API/UI code. When changing a request or response, inspect both sides and keep field names, status codes, and error handling aligned.
- Start local UI and API in separate terminals: from `node_client/`, run `npm ci` then `npm run dev`; from `GoServer/`, run `go run ./cmd/myserver`. The API can serve without Temporal, but refresh requests are unavailable until Temporal is reachable. For refresh processing, run `go run ./cmd/worker` from `GoServer/` and provide the configured external Temporal, email, and LLM services.

## Global Boundaries
- Always propose a brief implementation plan before editing files for non-trivial or cross-stack tasks.
- Never read, modify, or commit `.env` files or secrets.
- Never modify existing database migration files.
- Do not install new dependencies in either package without asking first.
