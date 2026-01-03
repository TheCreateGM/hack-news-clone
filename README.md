## HackNews (Hacker News Clone)

A fullstack mono-repo that recreates the core experience of `news.ycombinator.com` using:
- Frontend: React 18 (Vite + TypeScript) with loading skeletons, error states, better layout, and dark-mode awareness
- Backend: Go (chi), acting as a gateway to the official Hacker News API with simple in-memory caching, gzip compression, sensible timeouts

Reference for Hacker News API: [HackerNews/API on GitHub](https://github.com/HackerNews/API)


## Project Structure
```txt
HackNews/
  backend/
    cmd/server/
      main.go
    internal/
      cache/
        cache.go
      hn/
        client.go
        types.go
      server/
        router.go
    go.mod
    go.sum
  frontend/
    index.html
    package.json
    tsconfig.json
    vite.config.ts
    src/
      main.tsx
      App.tsx
      api.ts
      vite-env.d.ts
      utils/
        time.ts
      components/
        Navbar.tsx
        StoryCard.tsx
      pages/
        StoriesPage.tsx
        ItemPage.tsx
        NotFoundPage.tsx
      styles/
        index.css
```


## Requirements
- Go 1.21+
- Node 18+ and npm
- Ports: `8080` (backend), `5173` (frontend dev)


## Run Modes
There are two ways to run the app.

### 1) Development (recommended)
- Backend serves JSON on port 8080; frontend dev server runs on 5173.
- Visit the app at `http://localhost:5173`.

Commands:
```bash
# Terminal 1
cd backend
PORT=8080 go run ./cmd/server

# Terminal 2
cd frontend
npm install
npm run dev -- --host
```
(Optional) If you changed backend port/host, create `frontend/.env`:
```bash
VITE_API_BASE_URL=http://localhost:8080
```

### 2) Production-style (single port)
- Build the frontend, then have the backend serve static files + API on port 8080.
- Visit the app at `http://localhost:8080`.

Commands:
```bash
# Build frontend assets
cd frontend
npm install
npm run build

# Run backend and point it to the built assets
cd ../backend
FRONTEND_DIR="$(realpath ../frontend/dist)" PORT=8080 go run ./cmd/server
```
Notes:
- Root path `/` and any non-`/api` path will serve `index.html` with SPA fallback.
- Static assets under `/assets/*` are served with long-lived caching headers.
- Static directory can be overridden by `FRONTEND_DIR`. Default fallback attempts `../frontend/dist` relative to backend CWD.


## Backend (Go) — Configuration & Endpoints
Environment variables:
- `PORT` (default: `8080`)
- `HN_API_BASE_URL` (default: `https://hacker-news.firebaseio.com`) — do not include `/v0`; the code adds `/v0/...`
- `CACHE_DISABLED` (default: `false`) — set `true` to bypass cache while debugging
- `CORS_ALLOW_ORIGINS` (default: `*`)
- `FRONTEND_DIR` (optional) — path to built frontend (see Production-style)

Behavior:
- Gzip compression is enabled for common content types.
- Requests are capped by a per-request timeout and the HTTP server has read/write/idle timeouts.

Endpoints (JSON):
- `GET /healthz`
- `GET /api/topstories?page=1&limit=30`
- `GET /api/newstories?page=1&limit=30`
- `GET /api/beststories?page=1&limit=30`
- `GET /api/askstories?page=1&limit=30`
- `GET /api/showstories?page=1&limit=30`
- `GET /api/jobstories?page=1&limit=30`
- `GET /api/item/:id`
- `GET /api/user/:id`
- `GET /api/updates`

Notes:
- List endpoints fetch IDs from HN and paginate server-side, returning hydrated items for the requested page.
- Simple in-memory TTL cache keeps list IDs and items warm.

Quick checks:
```bash
# Health
curl -sS http://localhost:8080/healthz

# Top stories (first 5)
curl -sS "http://localhost:8080/api/topstories?page=1&limit=5" | jq ".items | length"

# One item
curl -sS http://localhost:8080/api/item/8863 | jq '{id, title, by, url}'
```


## Frontend (React + Vite) — Dev & Build
```bash
cd frontend
npm install
npm run dev -- --host   # http://localhost:5173

npm run build           # production build to frontend/dist
npm run preview         # preview production build
```
By default the frontend targets `http://localhost:8080` for API requests (override with `VITE_API_BASE_URL`).


## Debugging & Troubleshooting
- 404 at `http://localhost:8080/`
  - Expected in Dev mode (backend serves only JSON). Use `http://localhost:5173`.
  - For a single-port experience, build the frontend and run backend with `FRONTEND_DIR=...` as shown.
- Cannot connect to `:8080`
  - Start backend: `cd backend && PORT=8080 go run ./cmd/server`
  - Verify with: `curl -sS http://localhost:8080/healthz`
- Empty JSON or 0 bytes
  - Retry the request; ensure network access to HN API (the gateway proxies to `https://hacker-news.firebaseio.com/v0/...`).
  - Temporarily disable cache: `CACHE_DISABLED=true`.
- CORS errors in browser
  - Backend default `CORS_ALLOW_ORIGINS=*`. If customized, ensure the frontend origin is allowed.
- TypeScript error about `import.meta.env`
  - Ensure `frontend/src/vite-env.d.ts` exists.


## Security Notes
- HN comment text is HTML; current UI renders it with `dangerouslySetInnerHTML`.
  - For production, sanitize HTML (e.g., DOMPurify) before rendering.
- The gateway centralizes CORS and request shaping; add auth/rate limit/logging here as needed.


## Architectural Overview
- Backend
  - `internal/hn`: HTTP client for HN with typed models.
  - `internal/cache`: Generic TTL cache for list IDs and items.
  - `internal/server`: chi router, middleware, CORS, pagination, hydration, JSON responses, and static serving with SPA fallback.
- Frontend
  - Pages for lists and item details; components mirroring HN layout.
  - Client-side pagination via `?page` query param per list route.


## References
- Hacker News API documentation: [HackerNews/API](https://github.com/HackerNews/API)
