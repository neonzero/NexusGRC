# Full Implementation Plan for NexusGRC

## Summary
Create a new source-of-truth implementation roadmap document at `Project Docs/full_implementation_plan.md` that converts the PRD, `architecture.md`, and `platform_kernel_technical_architecture.md` into a build-ready plan.

Use the latest `architecture.md` as authoritative where documents conflict:
- Phase 0 uses pragmatic MVP infrastructure: embedded authorization, PostgreSQL outbox/events, PostgreSQL relationship traversal.
- OPA, Kafka, graph database, OpenSearch, and advanced deployment patterns remain explicit extraction paths.
- ABAC, tenant isolation, auditability, relationship metadata, event envelopes, and graph-ready modeling start from day one.

The plan will be optimized as a build roadmap: phases, epics, deliverables, dependencies, acceptance gates, and test strategy.

## Key Implementation Changes
- Add a complete phased roadmap:
  - Phase 0A: repository, local stack, contracts, database foundations, tenant/identity/taxonomy/entity registry.
  - Phase 0B: trust layer, RBAC/ABAC, policy decision logs, event/outbox, audit trail, evidence access logging.
  - Phase 0C: relationship layer, unified relationship table, impact traversal, graph projection event schema.
  - Phase 1: control plane, risk register, RCSA, issue creation, risk dashboards.
  - Phase 2: obligation library, mapping approval, compliance assessments, gap-to-issue flow.
  - Phase 3: audit universe, engagements, test procedures, findings, management responses, remediation.
  - Phase 4: dashboards, reporting, imports/exports, search, notifications, demo hardening.
- Include service ownership and boundaries for:
  - API Gateway/BFF
  - Identity and Access
  - Tenant Configuration
  - Taxonomy
  - Entity Registry
  - Entity Graph
  - Workflow
  - Evidence
  - Audit Trail
  - Search Projection
  - Notification
  - Reporting/Dashboard Projection
- Define implementation-ready technical decisions:
  - Go backend services.
  - Node.js/TypeScript API Gateway/BFF.
  - React + TypeScript + Vite frontend.
  - PostgreSQL 15+ as MVP operational store.
  - SQLC for Go database access.
  - OpenAPI 3.1 as API contract source.
  - PostgreSQL RLS where practical for tenant isolation.
  - Unified relationships table for graph-ready traversal.
  - Transactional outbox/event table for MVP.
  - MinIO locally and S3 Object Lock in production for evidence.
  - Embedded RBAC/ABAC authorization for MVP, with OPA/SpiceDB extraction path.
- Add explicit deliverables for each phase:
  - Required APIs.
  - Required database tables.
  - Required events.
  - Required frontend screens/components.
  - Required seed/demo data.
  - Required tests.
  - Completion gates.
- Include the Vendor Payment Management demo as the main integration milestone:
  - Process → Risk → Controls → Obligations → RCSA → Audit Test → Finding → Issue → Action Plan → Dashboard update → Audit trail.

## Public Interfaces and Contracts
- Define OpenAPI groups for:
  - Tenant
  - Identity
  - Role/Permission
  - Taxonomy
  - Entity Registry
  - Relationships
  - Workflow
  - Evidence
  - Audit Trail
  - Risk
  - Control
  - Obligation
  - Audit
  - Issue/Action
  - Search
  - Import/Export
- Define shared API standards:
  - Response envelope with `data` and `meta`.
  - Paginated list shape.
  - RFC 7807 error shape.
  - `requestId`, `correlationId`, `tenantId`, and authenticated actor context.
- Define shared data standards:
  - ULIDs for application IDs.
  - `tenant_id` on tenant-owned tables.
  - `created_at`, `created_by`, `updated_at`, `updated_by`, `deleted_at`, `valid_from`, `valid_to`, `version`.
  - Relationship metadata, approval status, effective dates, and evidence references.
- Define MVP event standards:
  - Event envelope.
  - Outbox publishing flow.
  - Idempotent consumers.
  - Audit projection.
  - Dashboard/search/notification projection hooks.

## Test Plan
- Phase gates require:
  - Unit tests for domain validation, scoring, policy helpers, event builders, and import validation.
  - Integration tests for repositories, RLS tenant isolation, workflows, evidence, relationships, and event/outbox behavior.
  - Contract tests against OpenAPI specs.
  - Cross-module tests proving failed control impact across Risk, Compliance, Audit, Issues, Events, and Dashboards.
  - Playwright E2E tests for:
    - Vendor Payment Management killer demo.
    - ABAC denial.
    - Evidence upload/download/reuse.
    - Control import validation.
    - Compliance gap to issue/action plan.
  - Load tests for:
    - Bulk import.
    - Search.
    - Dashboard projection.
    - Relationship impact traversal.
- Acceptance gates:
  - No phase is complete unless APIs, migrations, events, tests, seed data, and documentation for that phase are complete.
  - No module work can bypass shared kernel services for controls, relationships, workflow, evidence, authorization, or audit events.

## Assumptions
- The implementation plan will be created as a new Markdown document: `Project Docs/full_implementation_plan.md`.
- The latest `architecture.md` takes precedence over older kernel guidance where they conflict.
- The platform starts with pragmatic MVP infrastructure and keeps explicit extraction paths for OPA, Kafka, dedicated graph storage, OpenSearch, and EKS.
- The plan will not create code yet; it will create a decision-complete roadmap that another engineer or agent can implement immediately.
- `Review_notes.md` remains informational unless its content conflicts with the latest `architecture.md`; latest architecture decisions win.
