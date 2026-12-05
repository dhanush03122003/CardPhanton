# Frontend Instructions

## Tech Stack
- JavaScript with JSX, React 18, Vite 5, React Router 6, `@simplewebauthn/browser`, Tailwind CSS 3, PostCSS, and Autoprefixer.

## Commands
Run from `node_client/`:

| Purpose | Command |
| --- | --- |
| Install locked dependencies | `npm ci` |
| Development server | `npm run dev` |
| Production build | `npm run build` |
| Preview built app | `npm run preview` |
| Lint | Not configured in `package.json` |
| Type-check | Not configured; project is JavaScript/JSX with no TypeScript config |
| Format | Not configured in `package.json` |
| Tests | Not configured; no frontend test script or test files |

## Local Conventions
- `src/App.jsx` owns routes, app shell, theme, and cookie-backed session check; pages live in `src/pages/`; shared UI lives in `src/components/`.
- `src/api.js` centralizes credentialed `fetch` calls and `ApiError` parsing. Reuse it for API calls; include cookies and keep structured backend error details usable by the UI.
- Call the backend through `/api`; Vite proxies this prefix to `http://localhost:8080` on port `5173`.
- Use React function components and local hooks as in neighboring pages. Keep backend JSON field names and response/error behavior aligned with Go structs and handlers.

## Verification
- After frontend changes, run the available build: `npm run build`.
- Run the frontend's linter, type-checker, and tests when configured. They are currently absent; report that gap rather than inventing scripts or treating the build as a test suite.
