# ADR-005: Demo Persona Authentication

## Status
Accepted

## Context
The prototype needs quick persona switching for stakeholder evaluation.

## Decision
Keep `x-persona-id` for local demo only. Implement JWT login and bearer-token middleware before staging or external access.

## Consequences
The demo remains easy to test, but auth must be treated as a known release blocker.
