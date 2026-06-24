# Transport conventions (WebSocket & SSE)

Non-REST transports use JSON Schema in [`contracts/schemas/`](../../contracts/schemas/).

## WebSocket — `GET /ws`

Payload shape: [`ws-message.json`](../../contracts/schemas/ws-message.json)

| Field | Type | Notes |
|-------|------|-------|
| type | ping \| pong \| broadcast \| job_done | Message kind |
| payload | object | Arbitrary JSON |
| timestamp | ISO8601 | Server time |

Client sends `ping`; server replies `pong`. Worker broadcasts `job_done` on completion.

## SSE — `GET /sse/stream`

Event shape: [`sse-event.json`](../../contracts/schemas/sse-event.json)

| Field | Type | Notes |
|-------|------|-------|
| event | tick \| job_done | SSE event name |
| data | object | JSON payload |

Server sends periodic `tick` events; `job_done` when worker finishes.

## Not in OpenAPI validator

These paths are documented in OpenAPI info but bypass kin-openapi middleware.
