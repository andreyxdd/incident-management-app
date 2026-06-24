---
type: Glossary
title: Domain glossary
description: Canonical terms and definitions for this project.
tags: [domain]
---

# Glossary

Interview context only — not imported by application code.

| Term | Definition |
|------|------------|
| **Bounded context** | A cohesive model boundary (e.g. payments vs. ledger) with its own ubiquitous language; contexts integrate via explicit contracts, not shared entities. |
| **Audit event** | An immutable, append-only record of who did what, when, and on which resource — used for compliance review and incident reconstruction. |
| **RBAC** | Role-Based Access Control: permissions granted via roles rather than per-user ACLs; template ships auth stub only. |
| **Idempotency** | Safe retry semantics: repeating the same request with the same idempotency key produces the same outcome without duplicate side effects. |
| **Incident** | A tracked operational event with severity, lifecycle status, and optional assignee (`responsible_user_id`). |
| **Severity** | Incident impact level: `critical`, `high`, `medium`, `low`. |
