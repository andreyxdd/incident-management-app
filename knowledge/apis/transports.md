# Transports

WebSocket and SSE endpoints were removed when the app was narrowed to incident management only. REST under `/api/v1/` is the sole client transport today.

If realtime updates are needed later, add new paths and document them here and in `contracts/openapi.yaml`.
