# CLAUDE.md

Guidance for agents working in this repository.

Spoura is a shoe ecommerce app with cart, favorites, authentication and payments, split into two Vercel-deployed parts:

- **`spoura-frontend/`** — Preact + TypeScript + TailwindCSS + DaisyUI, built with Vite and `preact-iso` routing (`src/index.tsx`). Pages live in `src/pages/`, components in `src/components/`; API calls target `/api/*`.
- **`spoura-go-api/`** — Go Vercel serverless functions (each `api/*.go` is a function; routes are in `vercel.json` rewrites), Turso/libSQL (`db/connect.go`), shared types in `types/`, helpers in `funcs/`, integration tests in `test/` against a Turso test database. Tables: Product, User, CartItem, FavouriteItem, Order.

## Commands

```bash
# Frontend
cd spoura-frontend
npm install
npm run dev      # dev server
npm run build    # production build
npm run preview  # preview production build

# Backend
cd spoura-go-api
go test ./test/...                     # all tests
go test -v ./test/featured_test.go     # one test file
```

## Environment

Local `.env` files are required and never committed. Backend vars: `TURSO_DATABASE_URL`, `TURSO_AUTH_TOKEN`, `SESSION_KEY`. Both parts deploy to Vercel via their own `vercel.json`; demo: https://spoura-frontend.vercel.app/
