# ADR-009: Contract-First API Direction

## Status
Accepted

## Context
The OpenAPI spec exists but does not yet drive code generation.

## Decision
Treat OpenAPI 3.1 as the target contract source. Keep the current hand-written API while expanding the spec and staging generated client artifacts.

## Consequences
Contract drift is still possible until generation is fully adopted, but CI and generation targets now make the gap explicit.
