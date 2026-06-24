# Identity

Who this project is for, what it optimizes for, and what is out of scope.

## Audience

Fintech engineers in **live-coding interviews** and technical screeners evaluating system design, API hygiene, and security-minded backend work. The template demonstrates auditable REST APIs, contract-first development, and optional polyglot persistence without prescribing a specific financial product.

## Constraints

- **Security-first defaults:** structured logging, request validation, explicit health checks, auth middleware stub ready to wire.
- **Auditable APIs:** OpenAPI as source of truth; kin-openapi validation on REST; versioned contract workflow documented in `knowledge/apis/`.
- **Interview pace:** docker-compose one-command start; Swagger UI for Try-it-out; demo layer clearly separable from platform.

## Non-goals

- Production custody, wallet management, or regulatory compliance certification.
- Real RBAC/JWT implementation (stub only).
- Kubernetes, CI pipelines, or multi-tenant deployment patterns.
