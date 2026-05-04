# ADR-004: Transactional Outbox

## Status
Accepted

## Context
Material commands must update business state and audit/event state atomically.

## Decision
Write events and outbox rows in the same database transaction as business changes. Use an in-process relay for MVP and keep Kafka as a later extraction point.

## Consequences
The prototype gets reliable local event visibility while still requiring a production-grade relay and idempotent consumers before release.
