# NexusGRC Codebase Gap Analysis Report — Revision 2

**Version:** 2.0  
**Date:** 2026-05-03  
**Reviewer:** OpenCode  
**Scope:** Post-hardening review against `unified_grc_PRD.md`, `architecture.md`, `full_implementation_plan.md`, `platform_kernel_technical_architecture.md`, and `implementation_companion.md`  
**Conflict Rule:** `architecture.md` and `full_implementation_plan.md` are authoritative where documents conflict.

---

## 1. Executive Summary

Since the initial review, the codebase has undergone **significant Phase A hardening**. The team has closed foundational gaps in migrations, data model completeness, observability, event backbone, evidence storage, and CI/CD. This is a meaningful step toward the documented architecture.

**What Has Been Fixed:**
- CI/CD pipeline with GitHub Actions (lint, unit-test placeholder, build, E2E)
- 9 Architecture Decision Records (ADRs)
- Versioned database migrations (`golang-migrate` path)
- ULID adoption (`oklog/ulid/v2`)
- Expanded database schema: soft deletes, temporal fields, audit metadata, custom fields, search vectors, RLS policies
- Evidence presigned URL endpoints (upload/download)
- In-process event relay worker with idempotency tracking (`event_handler_log`)
- Expanded event envelope with full fields
- Permission-check API (`GET /permissions/check`)
- Object timeline and summary APIs
- Prometheus metrics endpoint (`/metrics`)
- Deep health checks (`/health/deep`)
- Structured JSON request logging with `requestId` and `correlationId`
- New E2E test covering foundation endpoints

**What Remains Open:**
- **No backend unit or integration tests** — the highest remaining risk.
- **No JWT authentication** — still using `x-persona-id` header.
- **No `sqlc`** — raw SQL remains throughout.
- **No contract tests** (Schemathesis) against the OpenAPI spec.
- **Frontend is still a flat tabbed shell** — no modular routing, no shared Object Detail Page Shell, no TanStack Query/Zustand, no Tailwind CSS.
- **RLS policies exist but are not enforced** — the app never sets `app.current_tenant` on DB connections.
- **Search vectors exist but are never populated** — no triggers or application logic updates `search_vector`.
- **No OpenTelemetry tracing** — only basic request logging and metrics.
- **Event relay is in-process only** — no async worker or retry/backoff logic.
- **Many Phase 0A API endpoints are still missing** (tenant CRUD, identity APIs, taxonomy, entity registry).

**Overall Assessment:**
- **Product Demo Readiness:** High — killer demo and new foundation endpoints work.
- **Engineering Foundation Readiness:** Medium — the spine is significantly stronger, but testing, auth, and frontend architecture remain blockers.
- **Frontend Modularity:** Low — still the single biggest UX gap versus the PRD.

---

## 2. Changes Since v1.0 Report

### 2.1 Infrastructure — Mostly Fixed

| Gap (from v1.0) | Status | Evidence |
|---|---|---|
| No CI/CD pipeline | **FIXED** | `.github/workflows/ci.yml` with web, api, and e2e jobs |
| Missing ADRs | **FIXED** | `adr/ADR-001` through `ADR-009` created and accepted |
| No database migration runner | **PARTIAL** | `migrations/0001_platform_hardening.up.sql` and `.down.sql` exist; `Makefile` has `migrate` target; `main.go` supports `--migrate-only` flag; schema is still applied at startup in demo mode |
| Minimal Makefile | **FIXED** | `build`, `lint`, `migrate`, `seed`, `generate`, `clean` added |
| Docker Compose missing Redis/Mailpit | **FIXED** | `redis:7-alpine` and `axllent/mailpit` added |
| No `go.work` / `pnpm-workspace.yaml` | **OPEN** | Still missing |
| No pre-commit hooks | **OPEN** | Still missing |

### 2.2 Data Model — Significantly Improved

| Gap (from v1.0) | Status | Evidence |
|---|---|---|
| Custom nanotime IDs instead of ULIDs | **FIXED** | `go.mod` includes `github.com/oklog/ulid/v2 v2.1.0`; `newID()` uses `ulid.Make().String()` |
| Missing soft deletes (`deleted_at`) | **FIXED** | Added to `risks`, `controls`, `obligations` schema and migration |
| Missing temporal fields (`valid_from`, `valid_to`) | **FIXED** | Added to `risks`, `controls`, `obligations` schema and migration |
| Missing audit metadata (`created_by`, `updated_by`) | **FIXED** | Added to `risks`, `controls`, `obligations` schema and migration |
| Missing custom fields (`custom_fields JSONB`) | **FIXED** | Added to `risks`, `controls`, `obligations`, `evidence` schema and migration |
| Missing search vectors (`search_vector TSVECTOR`) | **FIXED** | Added to `risks`, `controls`, `obligations`, `findings`, `issues` schema and migration; GIN indexes created |
| Missing evidence storage fields | **FIXED** | `storage_bucket`, `storage_key`, `uploaded_by`, `uploaded_at`, `version_history`, `retention_tag`, `legal_hold`, `approval_status`, `expires_at`, `related_objects` added |
| Missing event envelope fields | **FIXED** | `actor_role`, `causation_id`, `before_hash`, `after_hash`, `policy_decision_id`, `workflow_instance_id`, `signature`, `source_ip` added to `events` table and `insertEvent()` |
| Missing outbox fields | **FIXED** | `published`, `publish_attempts`, `last_error` added to `outbox_events` |
| Missing unique index on active relationships | **FIXED** | `ux_relationships_active` partial unique index created |
| Missing `event_handler_log` table | **FIXED** | Table created with `(event_id, handler_name)` unique constraint |
| No RLS policies | **FIXED** | `ALTER TABLE ... ENABLE ROW LEVEL SECURITY` + `CREATE POLICY tenant_isolation` on all tenant-owned tables |
| RLS not enforced in application code | **OPEN** | The app never calls `SET app.current_tenant = ...` before queries; policies use `current_setting('app.current_tenant', true)` with fallback to empty string, which effectively bypasses RLS in the current code |
| Search vectors never populated | **OPEN** | No triggers or application logic updates `search_vector`; current search still uses `LOWER(title || description) LIKE` |
| Soft delete logic missing in handlers | **OPEN** | Handlers do not filter `WHERE deleted_at IS NULL` |
| Temporal query support missing | **OPEN** | `valid_from`/`valid_to` exist but are not used in queries |

### 2.3 Backend Service Gaps — Partially Closed

| Gap (from v1.0) | Status | Evidence |
|---|---|---|
| Raw SQL instead of `sqlc` | **OPEN** | Still using `database/sql` with hand-written queries |
| No code generation from OpenAPI | **PARTIAL** | `scripts/generate-api-client.mjs` exists but only copies the YAML file; no actual TypeScript/Go generation |
| Simple `fmt.Printf` logging | **PARTIAL** | JSON structured logs added with `requestId`/`correlationId`/`status`/`durationMs`, but still using `fmt.Printf` instead of `uber-go/zap` |
| No OpenTelemetry tracing | **OPEN** | Still missing |
| No Prometheus metrics | **FIXED** | `/metrics` endpoint with `nexusgrc_http_requests_total` counter; latency/failure tracking in middleware |
| No `/health/deep` | **FIXED** | Added with DB, Redis, and MinIO dependency checks |
| No backend tests | **OPEN** | Zero `*_test.go` files in `services/api` |
| No contract tests | **OPEN** | Still missing |

### 2.4 Event & Audit Trail — Partially Closed

| Gap (from v1.0) | Status | Evidence |
|---|---|---|
| Missing event relay worker | **FIXED** | `relayOutbox()` implemented in `events.go`; called from request logging middleware after every request |
| Missing idempotency tracking | **FIXED** | `event_handler_log` table used in relay with `ON CONFLICT(event_id, handler_name) DO NOTHING` |
| Missing event types | **PARTIAL** | `PolicyDecisionLogged`, `EvidenceVersionCreated`, `EvidenceUploadUrlIssued` added; many still missing (`TenantCreated`, `UserCreated`, `TaxonomyCreated`, `EntityRegistered`, `NotificationCreated`, `SearchProjectionUpdated`) |
| Event relay has no retry/backoff | **OPEN** | `relayOutbox` commits on first attempt; `publish_attempts` is incremented but no error handling or retry logic exists |
| Event relay is synchronous per request | **OPEN** | Relay runs inside HTTP request logging middleware; this adds latency to every request and will not catch up under load |
| No Audit Trail Service projection | **OPEN** | Events are still queried directly from the `events` table |

### 2.5 Evidence Storage — Partially Closed

| Gap (from v1.0) | Status | Evidence |
|---|---|---|
| No presigned upload/download URLs | **FIXED** | `POST /evidence/{id}/upload-url` and `POST /evidence/{id}/download-url` implemented |
| No evidence access logging | **FIXED** | `EvidenceUploadUrlIssued`, `EvidenceDownloaded` events emitted |
| No actual file upload/download integration | **OPEN** | URLs point to MinIO but the frontend does not perform actual PUT/GET to MinIO; backend does not verify checksums or validate uploads |
| No content-addressable storage | **OPEN** | Still missing |
| No virus scanning integration readiness | **OPEN** | Still missing |

### 2.6 API & Contract Gaps — Partially Closed

| Gap (from v1.0) | Status | Evidence |
|---|---|---|
| Missing `GET /permissions/check` | **FIXED** | Implemented in `kernel_handlers.go` |
| Missing `GET /objects/{type}/{id}/timeline` | **FIXED** | Implemented in `kernel_handlers.go` |
| Missing `GET /objects/{type}/{id}/summary` | **FIXED** | Implemented in `kernel_handlers.go` |
| Missing evidence URL endpoints | **FIXED** | `POST /evidence/{id}/upload-url` and `/download-url` added |
| Missing tenant/identity APIs | **OPEN** | `GET /tenants/{id}`, `POST /users`, `GET /users`, `POST /roles`, `GET /roles`, `POST /tenant-memberships`, `GET /entity-types`, `GET /entities/{type}/{id}` still missing |
| Missing control lifecycle APIs | **OPEN** | `POST /controls/{id}/submit`, `/approve`, `/effectiveness` still missing |
| Missing risk scoring API | **OPEN** | `POST /risks/{id}/score` still missing |
| Missing RCSA template APIs | **OPEN** | `POST /rcsa/templates` still missing |
| Missing compliance assessment APIs | **OPEN** | `POST /compliance/assessments` still missing |
| Missing dashboard APIs | **OPEN** | `GET /dashboards/risk`, `/control-health`, `/compliance`, `/audit` still missing |
| Missing module-specific export endpoints | **OPEN** | `POST /exports/{type}` only has hardcoded `executive-report` |
| No pagination on list endpoints | **OPEN** | Still missing |
| No RFC 7807 full compliance | **OPEN** | `Problem` struct still lacks `instance` and field-level `errors` array |
| OpenAPI spec not synced | **OPEN** | `api-specs/nexusgrc.openapi.yaml` is still minimal; many handlers undocumented |

### 2.7 Security & Authorization — Partially Closed

| Gap (from v1.0) | Status | Evidence |
|---|---|---|
| No JWT authentication | **OPEN** | Still using `x-persona-id` header; no token validation |
| No Casbin/Oso | **OPEN** | Still using custom `authorize()` function in `app.go` |
| RLS policies exist but not enforced | **OPEN** | As noted above, `app.current_tenant` is never set on DB connections; the fallback to empty string bypasses the policy |
| Permission-check API | **FIXED** | `GET /permissions/check` implemented |
| Policy decision event emission | **FIXED** | `PolicyDecisionLogged` event now emitted |
| Cross-tenant API tests | **OPEN** | Still only ABAC probe; no explicit cross-tenant E2E test |

### 2.8 Observability — Partially Closed

| Gap (from v1.0) | Status | Evidence |
|---|---|---|
| Simple `fmt.Printf` logging | **PARTIAL** | JSON format with key fields but still `fmt.Printf`; no `zap` |
| No OpenTelemetry tracing | **OPEN** | Still missing |
| No Prometheus metrics | **FIXED** | `/metrics` with `nexusgrc_http_requests_total`; latency/failure counters in middleware |
| No `/health/deep` | **FIXED** | Implemented with DB/Redis/MinIO checks |
| No alerting rules | **OPEN** | Still missing |
| No Grafana dashboards | **OPEN** | Still missing |

### 2.9 Frontend — Unchanged Since v1.0

**No meaningful frontend changes were made.** The UI remains a single flat tabbed shell. This is the largest remaining gap.

| Gap (from v1.0) | Status |
|---|---|
| No modular routing (`/risks/:id`, `/audit/engagements/:id`) | **OPEN** |
| No shared Object Detail Page Shell | **OPEN** |
| No embedded Relationship Panel in object details | **OPEN** |
| No Evidence side panel | **OPEN** |
| No timeline/activity feed on objects | **OPEN** |
| No workflow status banner | **OPEN** |
| No persistent task inbox widget | **OPEN** |
| No TanStack Query | **OPEN** |
| No Zustand | **OPEN** |
| No Tailwind CSS | **OPEN** |
| No shared packages (`packages/ui`, `packages/auth`) | **OPEN** |
| No React Router | **OPEN** |

---

## 3. Remaining Gaps by Severity

### P0 — Block MVP Release (Still Open)

1. **No backend unit or integration tests.** Zero `*_test.go` files. This is the highest risk item.
2. **No JWT authentication.** The `x-persona-id` header is acceptable for local demo only.
3. **RLS policies exist but are not enforced.** The `tenant_isolation` policy falls back to empty string, which allows all rows. Either set `app.current_tenant` on every connection or the policy is decorative.
4. **Search vectors exist but are never populated.** The `search_vector` columns and GIN indexes are schema-only; the application search still uses `LOWER(...) LIKE`.
5. **Soft delete and temporal fields exist but are not used.** Handlers do not filter by `deleted_at` or `valid_from`/`valid_to`.
6. **Event relay runs synchronously inside HTTP middleware.** This adds request latency and will fail under load. It should be a background goroutine or worker.
7. **No contract tests.** The OpenAPI spec exists but is not validated against implementation.

### P1 — Required for Phase 0 Completion (Still Open)

8. **Adopt `sqlc`** for type-safe database access.
9. **Implement JWT middleware** with local login endpoint.
10. **Add shared kernel APIs:** tenant CRUD, identity CRUD, taxonomy, entity registry.
11. **Add module-specific dashboard endpoints** (`/dashboards/risk`, `/control-health`, `/compliance`, `/audit`).
12. **Add pagination** to all list endpoints.
13. **Sync OpenAPI spec** with all implemented handlers and add contract tests.
14. **Add OpenTelemetry tracing** and replace `fmt.Printf` with `uber-go/zap`.
15. **Add actual file upload/download flow** — frontend PUT/GET to MinIO, backend verify checksum.

### P2 — Frontend Modular Restructure (The Biggest UX Gap)

16. **Introduce React Router** with module-based routes (`/risks`, `/controls/:id`, `/audit/engagements`, etc.).
17. **Build the shared Object Detail Page Shell** with tabs: Overview, Relationships, Evidence, Timeline, Workflow, Issues & Actions, Audit Trail.
18. **Adopt TanStack Query** for server state and **Zustand** for client state.
19. **Migrate to Tailwind CSS** and extract shared components into `packages/ui`.
20. **Embed cross-module primitives** into the shell: `RelationshipPanel`, `EvidencePanel`, `Timeline`, `WorkflowBanner`, `TaskInboxWidget`.
21. **Add SSE endpoint** for real-time dashboard and notification updates.

### P3 — Polish and Future-Proofing (Still Open)

22. **Add API Gateway/BFF scaffolding** (even if minimal).
23. **Add feature flags** via environment variables.
24. **Add workflow template engine** instead of hardcoded task creation.
25. **Add cross-tenant E2E tests** beyond the ABAC probe.
26. **Add load tests** for bulk import, search, dashboard projection.
27. **Add pre-commit hooks** for linting/formatting.
28. **Add `go.work` and `pnpm-workspace.yaml`** for monorepo workspace support.

---

## 4. Recommendations for Next Sprint

Based on the progress so far, the next sprint should focus on **closing the remaining P0 items** while beginning the **frontend modular restructure**.

### Sprint Goal: "Testable, Secure, Searchable"

**Backend (Week 1):**
1. Write the first integration test using `testcontainers-go` that spins up PostgreSQL and validates the demo reset + tenant isolation.
2. Implement JWT authentication endpoint (`POST /auth/login`) and middleware. Preserve persona switching for demo mode via a mock issuer.
3. Fix RLS enforcement: set `app.current_tenant` on every DB connection using a connection pool wrapper or `sql.Tx` setup.
4. Add PostgreSQL triggers to auto-populate `search_vector` on insert/update, or update application queries to use `tsvector`.
5. Move `relayOutbox` out of HTTP middleware into a background goroutine with a ticker.

**Backend (Week 2):**
6. Add `sqlc` for at least the `events`, `outbox_events`, and `policy_decisions` tables.
7. Add contract tests with `schemathesis` against the OpenAPI spec in CI.
8. Add `uber-go/zap` and OpenTelemetry tracing.
9. Add the remaining shared kernel APIs (tenant, user, role, entity registry).

**Frontend (Weeks 1–2):**
10. Add React Router and define module routes.
11. Extract the existing view components into module-specific pages.
12. Build the `ObjectDetailShell` component for Control and Risk as a proof of concept.
13. Adopt TanStack Query for data fetching.

---

## 5. Conclusion

The hardening work completed since v1.0 is **substantial and meaningful**. The database schema, event backbone, observability baseline, evidence storage, and CI/CD pipeline are now aligned with the documented architecture in principle. The ADRs provide a clear decision trail.

However, three categories remain critical:

1. **Testing:** Zero backend tests is unacceptable for a production-bound MVP.
2. **Authentication:** The `x-persona-id` header must be replaced with JWT before staging.
3. **Frontend Architecture:** The flat tabbed UI does not communicate the modular product vision. This is the most visible gap to stakeholders and design partners.

The recommended path is to **harden the backend P0 items in parallel with the frontend modular restructure**. Do not defer the frontend restructure until all backend work is complete — the UX is the primary differentiator, and the current flat shell undermines the "unified control plane" positioning.

**Overall Progress:** ~35% of the v1.0 gaps have been closed. The remaining 65% are concentrated in testing, auth, frontend architecture, and API completeness.

---

*End of Report*
