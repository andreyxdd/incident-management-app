# Identity

Who this project is for, what it optimizes for, and what is out of scope.

## Audience

Engineers and evaluators working with an **Incident Management API** — tracking operational incidents with severity, lifecycle status, and assignees. The stack demonstrates contract-first REST design, OpenAPI validation, and a focused React UI.

## Constraints

- **Security-first defaults:** structured logging, request validation, explicit health checks, auth middleware stub ready to wire.
- **Auditable APIs:** OpenAPI as source of truth; kin-openapi validation on REST; workflow documented in `knowledge/apis/`.
- **Fast local start:** docker-compose one-command start; Swagger UI for Try-it-out.

## Non-goals

- Production incident response workflows (on-call paging, runbooks, SLAs).
- Real RBAC/JWT implementation (stub only).
- Kubernetes, CI pipelines, or multi-tenant deployment patterns.
