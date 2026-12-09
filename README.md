# Penny

Penny is a personal expense tracker with monthly budgets, visual spending reports, and CSV export, built with a Go + SQLite backend and a React + TypeScript frontend. All amounts are tracked in Indian Rupees (INR, ₹).

## Screenshots

- Dashboard (Light & Dark): `docs/screenshots/dashboard.png` *(placeholder)*
- Transactions & Filters: `docs/screenshots/transactions.png` *(placeholder)*
- Monthly Budgets: `docs/screenshots/budgets.png` *(placeholder)*

## Architecture

```mermaid
flowchart LR
  Browser["React + Vite SPA"] -->|"Axios + JWT Bearer\n(auto refresh on 401)"| Proxy["Vite Dev Proxy / Nginx"]
  Proxy -->|"/api/* & /health/*"| Chi["Go Chi Router + Middleware"]
  Chi --> Handlers["Handlers (parse, validate, respond)"]
  Handlers --> Services["Services (business rules, reports, CSV)"]
  Services --> Repos["Repositories (parameterized SQL)"]
  Repos --> SQLite[("SQLite (modernc.org/sqlite)")]
```

## Entity-Relationship Diagram

```mermaid
erDiagram
  users ||--o{ refresh_tokens : has
  users ||--o{ categories : owns
  users ||--o{ transactions : records
  users ||--o{ budgets : sets
  categories ||--o{ transactions : classifies
  categories ||--o{ budgets : limits

  users {
    text id PK
    text email UK
    text name
    text password_hash
    text created_at
  }
  refresh_tokens {
    text id PK
    text user_id FK
    text token_hash UK
    text expires_at
    text revoked_at
    text created_at
  }
  categories {
    text id PK
    text user_id FK
    text name
    text type
    text color
    text created_at
  }
  transactions {
    text id PK
    text user_id FK
    text category_id FK
    text type
    integer amount_paise
    text occurred_on
    text note
    text created_at
  }
  budgets {
    text id PK
    text user_id FK
    text category_id FK
    text month
    integer limit_paise
    text created_at
  }
```

## Setup (Windows PowerShell)

### 1. Configure environment

```powershell
Copy-Item .env.example .env
```

Update `JWT_SECRET` in `.env` for non-development environments.

### 2. Seed demo data and run the backend

```powershell
go run ./cmd/seed
go run ./cmd/server
```

The API listens on `http://localhost:8080` and runs SQLite migrations from `migrations/` automatically on startup.

### 3. Run the frontend

```powershell
Set-Location frontend
npm install
npm run dev
```

Open `http://localhost:5173`. Vite proxies `/api` and `/health` requests to `http://localhost:8080`.

### 4. Run tests

```powershell
# Backend tests (run with -race on Linux/Docker or macOS/Windows with CGO)
go test -v ./...

# Frontend tests & build
Set-Location frontend
npm test
npm run build
```

## Setup (Docker)

```powershell
Copy-Item .env.example .env
docker compose up --build -d
docker compose exec backend /app/seed
```

- Frontend: `http://localhost:3000`
- Backend health: `http://localhost:8080/health/ready`
- SQLite database is persisted in the `penny_data` Docker volume.

## Demo Credentials

- **Email:** `demo@penny.in`
- **Password:** `DemoPass123!`

The seed command creates this user with the 10 default categories, 7 current-month budgets, and 300 realistic INR transactions spanning the last 6 months. Pass `-reset` (`go run ./cmd/seed -reset`) to regenerate the demo dataset.

## Environment Variables

| Variable | Default | Description |
| --- | --- | --- |
| `APP_ENV` | `development` | `development`, `test`, or `production` |
| `PORT` | `8080` | HTTP server port |
| `DATABASE_PATH` | `./data/penny.db` | Path to SQLite database file |
| `JWT_SECRET` | Ephemeral in dev; required in prod | HMAC-SHA256 signing secret for access tokens |
| `ACCESS_TOKEN_TTL` | `15m` | JWT access token lifetime |
| `REFRESH_TOKEN_TTL` | `168h` | Refresh token lifetime (7 days) |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:5173,http://localhost:3000` | Comma-separated allowed CORS origins |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error` |

## API Overview

See [api.http](api.http) for runnable sample requests.

- **Health:** `GET /health/live`, `GET /health/ready`
- **Auth:** `POST /api/auth/register`, `POST /api/auth/login`, `POST /api/auth/refresh`, `POST /api/auth/logout`
- **Categories:** `GET /api/categories`, `POST /api/categories`, `PATCH /api/categories/{id}`, `DELETE /api/categories/{id}`
- **Transactions:** `GET /api/transactions`, `POST /api/transactions`, `PUT /api/transactions/{id}`, `DELETE /api/transactions/{id}`
- **Budgets:** `GET /api/budgets?month=YYYY-MM`, `PUT /api/budgets`, `DELETE /api/budgets/{id}`
- **Reports:** `GET /api/reports/summary`, `GET /api/reports/spending-by-category`, `GET /api/reports/monthly-trend`, `GET /api/reports/daily-spending`, `GET /api/reports/top-expenses`
- **Export:** `GET /api/export/transactions.csv`

All error responses share `{status, code, message, fieldErrors[], requestId}`.

## Design Decisions

- **Money as integer paise:** Every monetary amount is stored as `INTEGER` paise in SQLite and transferred as integer paise in JSON (`amountPaise`, `limitPaise`) to avoid floating-point rounding drift. The frontend formats paise into INR (`₹`) with `tabular-nums`, and CSV export formats integer paise as decimal rupees (`1234.56`).
- **SQL aggregates for reports & budgets:** Summary totals, category breakdowns, monthly trends, daily spending, top 5 expenses, and monthly budget spend are computed directly in SQLite via `SUM`, `GROUP BY`, and `LEFT JOIN`—eliminating N+1 queries and in-memory row summation.
- **Budget status rules:** Computed server-side using exact integer thresholds: `"ok"` when `spent < 80%` of limit, `"warning"` for `80%–99.9%`, and `"over"` when `spent >= 100%` (or `spent > 0` on a `0` limit).
- **CSV injection protection:** Exported cells starting with `=`, `+`, `-`, `@`, `\t`, or `\r` are prefixed with a single quote (`'`) before writing to `encoding/csv` while streaming row-by-row.

## Future Improvements

- Recurring transaction templates (monthly rent, salary, subscriptions)
- Multi-account / wallet tracking (UPI, bank, credit card)
- CSV import with duplicate detection
- Budget rollover and annual summary view
