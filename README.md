# Incident Management API

Go + React app for tracking operational incidents. Contract-first REST API with OpenAPI validation and a React UI.

## Quick start

```bash
cp .env.example .env
make up          # postgres, api, frontend
```

| Service | URL |
|---------|-----|
| Frontend | http://localhost:5173 |
| API | http://localhost:8080 |
| Swagger UI | http://localhost:8080/swagger/ |
| OpenAPI spec | http://localhost:8080/openapi.yaml |

Host-native dev: `make dev-db` then run `go run ./cmd/api` from `backend/` and `pnpm dev` in `frontend/`.

### Host DB port (`make dev-db` only)

`make up` keeps postgres on the **internal Docker network** (no host port bind).

`make dev-db` merges `docker-compose.ports.yml` to publish an offset host port (default in `.env.example`):

| Service | Host port | Container port |
|---------|-----------|----------------|
| Postgres | `POSTGRES_PORT` (5433) | 5432 |

### Troubleshooting

**`port is already allocated` on `make up`** — set `API_PORT` / `FRONTEND_PORT` in `.env` (e.g. `8081` / `5174`). Stop orphaned containers: `docker ps` and `docker stop …`.

**`port is already allocated` on `make dev-db`** — set `POSTGRES_PORT` in `.env` to a free port.

## API

Incident endpoints under `/api/v1/`:

| Method | Path | Notes |
|--------|------|-------|
| GET | `/users` | Seeded assignees |
| GET | `/incidents?offset&limit` | Paginated list |
| POST | `/incidents` | Create (status always `open`) |
| GET | `/incidents/{id}` | Detail |
| PATCH | `/incidents/{id}` | Update status / assignee |

See `knowledge/modules/incidents.md` and `contracts/openapi.yaml`.

## Contract workflow

1. Edit `contracts/openapi.yaml`
2. `make contracts` — copies spec, regen TS + Go types
3. Update handlers + React hooks
4. `make verify-contract` — kin-openapi tests

CI hook: `make contracts-check` fails if generated files drift.

## Extension points

See `knowledge/apis/rest.md`.

## Upgrade paths

- Real JWT/RBAC in `http/auth.go`
- Pact consumer/provider tests
