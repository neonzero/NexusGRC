# ADR-002: Modular Go API Boundaries

## Status
Accepted

## Context
The plan allows one modular Go API for the MVP vertical slice while documenting future service extraction.

## Decision
Keep one deployable Go API for now, but enforce package boundaries around identity, authorization, evidence, workflow, events, risks, controls, compliance, audit, issues, and dashboards as the next implementation step.

## Consequences
This avoids premature distributed systems overhead while making future extraction to services or a BFF/API gateway explicit.
