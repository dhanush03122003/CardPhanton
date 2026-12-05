# CardPhanton Frontend

This is the repository's active and only frontend: a React 18 single-page application built with Vite. It uses React Router, Tailwind CSS, and `@simplewebauthn/browser` for passkey authentication. The separate `frontend/` Flutter project is legacy and is not part of the normal frontend workflow.

## Requirements and local setup

Use Node.js and npm compatible with the lockfile. From this directory:

```bash
npm ci
npm run dev
```

Vite serves the app on `http://localhost:5173`. Its dev server proxies `/api` to `http://localhost:8080`; start the Go server from `../GoServer` in another terminal. The backend CORS and WebAuthn origins must match the browser origin. WebAuthn works on `localhost` as a secure context; non-local deployments need HTTPS and matching relying-party settings.

## Other available scripts

```bash
npm run build
npm run preview
```

The production bundle is written to `dist/`. `preview` serves that built bundle locally. `package.json` does not define lint, type-check, formatting, or test scripts.

## Structure

- `src/App.jsx` — routes, session check, theme, and app shell.
- `src/api.js` — credentialed API requests and normalized `ApiError` values.
- `src/components/` — shared navbar and toast UI.
- `src/pages/` — login, registration, dashboard, cards, Google consent callback, and admin screens.
- `vite.config.js` — local port and API proxy.

Authentication uses HTTP-only cookies. Browser requests include credentials; the app does not persist the authentication token in JavaScript storage. Google OAuth returns through `/google/callback`, which forwards the callback query to the configured backend origin.

## Configuration

The Vite proxy targets `http://localhost:8080` for local development. `GoogleCallback.jsx` accepts `VITE_API_ORIGIN` when the OAuth callback must target a separate backend origin; otherwise it uses `http://localhost:8080` on localhost and the current origin elsewhere. Keep this value and the backend's allowed client/relying-party origins consistent. Do not commit credentials or local environment files.
