---
type: Module
title: Incident management
description: CRUD-ish incident tracking with user assignment.
tags: [incidents, api]
---

# Incident management

## Scope

Track operational incidents: title, description, severity, status, optional assignee (`responsible_user_id`).

## API

Prefix `/api/v1/`. See [`contracts/openapi.yaml`](../../contracts/openapi.yaml) tag **Incidents**.

| Method | Path | Notes |
|--------|------|-------|
| GET | `/users` | Seeded users for assignee dropdown |
| GET | `/incidents?offset&limit` | Paginated list |
| POST | `/incidents` | Server generates UUID `id` |
| GET | `/incidents/{id}` | 404 if missing |
| PATCH | `/incidents/{id}` | Only `status` + `responsible_user_id`; invalid FK → 400 |

## Status rules

- Create accepts: `open`, `in-progress`, `resolved`, `cancelled`
- Patch accepts: `in-progress`, `resolved`, `cancelled` only

## Backend

- Package: `backend/internal/incidents/`
- GORM models: `users`, `incidents` (FK on `responsible_user_id`)
- `Migrate(db)` — AutoMigrate + seed 5 users if empty

## Frontend

Routes under `/incidents`, `/incidents/new`, `/incidents/:id`.
