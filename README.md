# DevTicketing

Full-stack ticketing practice project.

| Part        | Stack                                                  | Port   |
| ----------- | ------------------------------------------------------ | ------ |
| `frontend/` | SvelteKit 3, Svelte 5 (runes), TypeScript, Tailwind v4 | `5173` |
| `backend/`  | Go, Gin, GORM                                          | `8080` |
| Database    | PostgreSQL                                             | `5432` |

The browser only talks to the SvelteKit server, which calls the Go API (BFF pattern).
Architecture and coding rules: [STANDARDS.md](STANDARDS.md).

## Requirements

- Go (see `backend/go.mod`)
- Node.js + pnpm
- A running PostgreSQL database

## Running locally

### 1. Backend

Create `backend/.env`:

```env
DATABASE_URL=postgres://user:password@localhost:5432/ticketing?sslmode=disable
PORT=8080 # optional, defaults to 8080
```

```sh
cd backend
go run ./cmd/api
```

Tables are created automatically on startup (GORM `AutoMigrate`). Check `http://localhost:8080/health`.

### 2. Frontend

```sh
cd frontend
pnpm install
pnpm dev
```

Open `http://localhost:5173`. By default it calls the API at `http://localhost:8080`; to change that, set
`API_BASE_URL` in `frontend/.env` (declared and validated in `frontend/src/env.ts`).

## Frontend scripts

| Command       | What it does                   |
| ------------- | ------------------------------ |
| `pnpm dev`    | Dev server with HMR            |
| `pnpm build`  | Production build               |
| `pnpm format` | Format all files with Prettier |
| `pnpm lint`   | Prettier check + ESLint        |
| `pnpm check`  | Type check with `svelte-check` |

Run `pnpm format`, `pnpm lint` and `pnpm check` before committing.
