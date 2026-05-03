# ADR-001: PostgreSQL-First MVP

## Status
Accepted

## Context
The MVP needs a reliable integrated data spine before introducing Kafka, graph databases, OpenSearch, or cloud deployment complexity.

## Decision
Use PostgreSQL as the system of record for tenant data, relationships, events, tasks, and prototype search. Keep extraction paths documented for Kafka, OpenSearch, and graph storage.

## Consequences
The vertical slice remains easy to run locally while the schema must be hardened with migrations, RLS, event envelope fields, and search indexes before broader module expansion.
