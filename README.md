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

### Host DB ports (`make dev-db` only)

`make up` keeps postgres/redis/mongo on the **internal Docker network** (no host port bind — avoids clashes with other stacks).

`make dev-db` merges `docker-compose.ports.yml` to publish offset host ports (defaults in `.env.example`):

| Service | Host port | Container port |
|---------|-----------|----------------|
| Postgres | `POSTGRES_PORT` (5433) | 5432 |
| Redis | `REDIS_PORT` (6380) | 6379 |
| Mongo | `MONGO_PORT` (27018) | 27017 |

### Troubleshooting

**`port is already allocated` on `make up`** — set `API_PORT` / `FRONTEND_PORT` in `.env` (e.g. `8081` / `5174`). Stop orphaned containers: `docker ps` and `docker stop …`.

**`port is already allocated` on `make dev-db`** — set `POSTGRES_PORT` / `REDIS_PORT` / `MONGO_PORT` in `.env` to free ports.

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
