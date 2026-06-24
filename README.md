# Live Coding Fullstack Template

Go + React monorepo for fintech live-coding interviews. **Platform** code is domain-neutral; **demo** layer shows Postgres, Mongo, Redis, WS, SSE, and async jobs.

## Quick start

```bash
cp .env.example .env
make up          # full profile: postgres, mongo, redis, api, worker, frontend
```

| Service | URL |
|---------|-----|
| Frontend | http://localhost:5173 |
| API | http://localhost:8080 |
| Swagger UI | http://localhost:8080/swagger/ |
| OpenAPI spec | http://localhost:8080/openapi.yaml |

Host-native dev: `make dev-db` then run `go run ./cmd/api` and `pnpm dev` in `frontend/`.

### Host DB ports

Compose publishes infra on offset host ports so they don't clash with other local stacks (defaults in `.env.example`):

| Service | Host port | Container port |
|---------|-----------|----------------|
| Postgres | `POSTGRES_PORT` (5433) | 5432 |
| Redis | `REDIS_PORT` (6380) | 6379 |
| Mongo | `MONGO_PORT` (27018) | 27017 |

`make up` uses internal Docker networking; host ports matter for `make dev-db` and host-native `go run`.

### Troubleshooting

**`Bind for :::5432 failed: port is already allocated`** — another stack owns that port. Copy `.env.example` to `.env` and keep the offset defaults, or set `POSTGRES_PORT` / `REDIS_PORT` / `MONGO_PORT` to free ports.

**API/worker exit immediately on startup** — usually DNS not ready before deps are healthy. Services retry connects for ~30s and have `restart: unless-stopped`; `docker compose logs api` if still failing.

## Generality split

| Layer | Path | Rule |
|-------|------|------|
| Platform | `backend/internal/platform/`, `http/`, `ws/`, `sse/`, `worker/` | No business nouns |
| Demo | `backend/internal/demo/`, `frontend/src/pages/demo/` | Safe to delete |
| Contract | `contracts/openapi.yaml` | Source of truth |

## Compose profiles

| Profile | Services |
|---------|----------|
| `full` (default) | postgres, mongo, redis, api, worker, frontend |
| `minimal` | postgres, redis, api, frontend (`MONGO_ENABLED=false`) |
| `api-only` | postgres, api |

```bash
docker compose --profile minimal up -d
```

## Contract workflow

1. Edit `contracts/openapi.yaml`
2. `make contracts` — copies spec, regen TS + Go types
3. Update handlers + React hooks
4. `make verify-contract` — kin-openapi tests

CI hook: `make contracts-check` fails if generated files drift.

## Extension points

See `knowledge/apis/rest.md` and `knowledge/apis/transports.md`.

## Upgrade paths

- Pact consumer/provider tests
- Real JWT/RBAC in `http/auth.go`
- `backend/internal/domain/` for DDD aggregates
