# REST API conventions

## Source of truth

[`contracts/openapi.yaml`](../../contracts/openapi.yaml) defines all REST endpoints. Run `make contracts` after edits.

## Codegen outputs

| Artifact | Tool | Path |
|----------|------|------|
| TypeScript types | openapi-typescript | `frontend/src/api/schema.d.ts` |
| Go types | oapi-codegen (types only) | `backend/internal/contract/types.gen.go` |

Handlers implement chi routes manually and use generated Go types for encode/decode.

## Extension: new resource

1. Add path + schemas to `openapi.yaml` (tag **Incidents** or a new domain tag).
2. `make contracts`
3. Add handler under `backend/internal/<name>/` (see `backend/internal/incidents/`).
4. Register route in `backend/internal/http/router.go`.
5. Add React Query hook in `frontend/src/api/hooks.ts`.

## Validation

kin-openapi middleware on REST routes returns **400** with structured field errors for schema mismatch:

```json
{ "error": "validation failed", "fields": { "title": "required" } }
```

See [`incident-create-validation.md`](incident-create-validation.md) for POST `/incidents` rules. Generic failures (malformed JSON, 404, 500) use flat `{ "error": "..." }`.

## Auth

Empty stub at `backend/internal/http/auth.go` — wire before exposing sensitive routes in production.
