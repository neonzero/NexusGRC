# ADR-003: Embedded Authorization For MVP

## Status
Accepted

## Context
OPA/Casbin/Oso integration is documented but would slow the first vertical slice.

## Decision
Use embedded RBAC/ABAC checks for MVP with policy decision logging and event emission. Preserve a clear path to Casbin or OPA once policy complexity increases.

## Consequences
Authorization remains testable and auditable now, but the custom policy function must not grow unchecked.
