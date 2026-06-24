# POST /api/v1/incidents — validation errors

## Shape (400)

Field validation returns `ValidationErrorResponse`:

```json
{
  "error": "validation failed",
  "fields": {
    "title": "required",
    "severity": "must be one of: critical, high, medium, low"
  }
}
```

- `error` is always the stable string `validation failed` for field errors.
- `fields` maps JSON property names to human-readable messages.

Generic failures (malformed JSON, 404, 500) keep flat `ErrorResponse`:

```json
{ "error": "..." }
```

## Layers

1. **kin-openapi middleware** — schema mismatch on request body (missing required, minLength, enum, UUID format). Returns 400 with `fields` when parseable.
2. **Handler `ValidateCreate`** — business rules after decode: title length, non-empty description, severity enum, optional `responsible_user_id` FK (`unknown user`).

Create does **not** accept `status` in the body; status is always `open`.

## Field messages

| Field | Rules | Example messages |
|-------|-------|------------------|
| `title` | required, 1–255 chars | `required`, `must be at most 255 characters` |
| `description` | required, non-empty | `required` |
| `severity` | required, enum | `required`, `must be one of: critical, high, medium, low` |
| `responsible_user_id` | optional UUID + FK | `unknown user` |

## Frontend

`apiFetch` throws `ApiValidationError` with `fields`. `CreateIncidentPage` maps them to Ant Design `Form.setFields`.

## Code

- OpenAPI: `ValidationErrorResponse`, `CreateIncidentRequest.description.minLength: 1`
- Backend: `internal/incidents/validate.go`, `internal/response/json.go`, `internal/http/validate.go`
