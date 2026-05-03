# ADR-008: Observability Baseline

## Status
Accepted

## Context
The MVP needs operational visibility before adding more workflows.

## Decision
Add structured JSON request logs, `/metrics`, and `/health/deep` immediately. Add OpenTelemetry and richer Prometheus metrics as Phase A hardening.

## Consequences
The local stack has basic health and latency visibility while full tracing remains pending.
