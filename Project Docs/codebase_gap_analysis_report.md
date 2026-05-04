# NexusGRC Codebase Gap Analysis Report — Revision 5

**Version:** 5.0  
**Date:** 2026-05-04  
**Reviewer:** OpenCode  
**Scope:** Post-remediation review after closing P1 pagination, P2 modular routing, P2 object detail shell expansion, P2 module dashboards, and P1 OpenTelemetry tracing.  
**Conflict Rule:** `architecture.md` and `full_implementation_plan.md` remain authoritative where documents conflict.

---

## 1. Executive Summary

Since Revision 4, the codebase has closed four significant P1/P2 gaps:

1. **Pagination and filtering** is now implemented on list endpoints (`/risks`, `/controls`, `/issues`) with full-text search integration, sortable columns, and filterable fields.
2. **Frontend modular architecture** is substantially complete — `App.tsx` now uses React Router with dedicated routes for 7 object detail pages.
3. **Object Detail Shell coverage** expanded from 2 types (Control, Risk) to 7 types (Control, Risk, Obligation, Evidence, Audit Test, Finding, Issue). Action Plan remains embedded within Issue/Finding detail.
4. **Module-specific dashboards** are implemented on the backend (`/dashboard/risk`, `/dashboard/compliance`, `/dashboard/audit`, `/dashboard/control`) with KPIs, aggregations, and domain-specific analytics.
5. **OpenTelemetry tracing infrastructure** is wired with HTTP middleware, DB query spans, and development stdout exporter.

**Material remediation completed (since Rev 4):**
- Added `pagination.go` with `parseQueryOptions` and `writePaginatedResponse` for unified list envelope format.
- Added pagination, sorting, full-text search (`search_vector`), and field filtering to `/risks`, `/controls`, and `/issues` list endpoints.
- Added 5 new detail page components (`ObligationDetailPage`, `EvidenceDetailPage`, `AuditTestDetailPage`, `FindingDetailPage`, `IssueDetailPage`) using the shared `ObjectDetailShell`.
- Added frontend hooks for all new detail endpoints (`useObligation`, `useEvidenceItem`, `useAuditTest`, `useFinding`, `useIssue`).
- Added `dashboard_handlers.go` with 4 module-specific dashboard endpoints.
- Added `telemetry.go` with OpenTelemetry SDK initialization, HTTP span middleware, DB query span middleware, and trace utilities.
- Updated `go.mod` with OpenTelemetry dependencies (`go.opentelemetry.io/otel`, `sdk`, `trace`).
- Expanded OpenAPI spec from 526 to 611 lines, adding dashboard routes and pagination parameters (46 paths total).

**Verification completed:**
- Frontend TypeScript compilation passes (`tsc -b`).
- Frontend Vite production build passes (`vite build`).
- Backend unit and integration tests pass (`go test ./...`).

---

## 2. Changes Since Revision 4

### 2.1 Backend — New Files

| File | Description |
|---|---|
| `services/api/internal/platform/pagination.go` | Pagination engine: `parseQueryOptions` extracts `page`, `perPage`, `orderBy`, `orderDir`, `search`, and `filter[...]` params. `writePaginatedResponse` returns unified `{data, meta}` envelopes with `total`, `totalPages`, `hasNext`, `hasPrev`. |
| `services/api/internal/platform/telemetry.go` | OpenTelemetry tracing: `InitTelemetry` with stdout exporter, `HTTPMiddleware` for request spans, `DBMiddleware` for query spans, `StartSpan`, `AddEvent`, `RecordError`, `TraceOperation`, `TimedOperation`. |
| `services/api/internal/platform/dashboard_handlers.go` | Four module dashboards: `handleRiskDashboard`, `handleComplianceDashboard`, `handleAuditDashboard`, `handleControlDashboard`. Each returns KPIs, aggregations, and top records. |

### 2.2 Backend — Modified Files

| File | Changes |
|---|---|
| `services/api/internal/platform/app.go` | Added `EnableTelemetry`, `ServiceName`, `Environment` to `Config`. `NewApp` conditionally calls `InitTelemetry`. Router registers 4 dashboard routes. Middleware chain includes conditional `HTTPMiddleware`. `withActor` implements runtime RLS hardening via dedicated `sql.Conn` + `set_config`. |
| `services/api/internal/platform/handlers.go` | `/risks`, `/controls`, `/issues` now use `parseQueryOptions` for pagination, sorting, full-text search, and field filtering. Returns `writePaginatedResponse`. Soft delete and temporal filters preserved on all queries. |
| `services/api/cmd/api/main.go` | Added `OTEL_ENABLED`, `OTEL_SERVICE_NAME`, `OTEL_ENVIRONMENT` env var parsing. Passes telemetry config to `platform.NewApp`. |
| `services/api/go.mod` | Added `go.opentelemetry.io/otel v1.28.0`, `otel/sdk`, `otel/trace`. |
| `api-specs/nexusgrc.openapi.yaml` | Expanded from 526 to 611 lines. Added `/dashboard/{risk,compliance,audit,control}` endpoints, pagination parameters (`page`, `perPage`, `orderBy`, `orderDir`, `search`), and detail/timeline routes. 46 paths documented. |

### 2.3 Frontend — New Files

| File | Description |
|---|---|
| `apps/web/src/pages/ObligationDetailPage.tsx` | Routed obligation detail using `ObjectDetailShell`. Shows compliance requirement, satisfying controls, coverage analysis, gap status, evidence, timeline, workflow, related issues. |
| `apps/web/src/pages/EvidenceDetailPage.tsx` | Routed evidence detail. Shows file metadata, checksum, linked controls/audit tests, upload/download/reuse actions, lifecycle, usage tracking, timeline. |
| `apps/web/src/pages/AuditTestDetailPage.tsx` | Routed audit test detail. Shows procedure, results, linked control, evidence, timeline, workflow tasks, findings with pass/fail visualization. |
| `apps/web/src/pages/FindingDetailPage.tsx` | Routed finding detail. Shows severity, linked control/risk/obligation/audit test, related issues, action plans, tasks, timeline, remediation workflow. |
| `apps/web/src/pages/IssueDetailPage.tsx` | Routed issue detail. Shows remediation metadata, source finding, action plans, tasks, timeline, workflow. |

### 2.4 Frontend — Modified Files

| File | Changes |
|---|---|
| `apps/web/src/App.tsx` | Added 5 new detail routes (`/obligations/:id`, `/evidence/:id`, `/audit-tests/:id`, `/findings/:id`, `/issues/:id`). Total 7 detail routes + catch-all for legacy views. |
| `apps/web/src/hooks/useApi.ts` | Added `useObligation`, `useEvidenceItem`, `useAuditTest`, `useFinding`, `useIssue` query hooks. Added `useIssueEvidenceUploadURL`, `useIssueEvidenceDownloadURL` mutation hooks. |

---

## 3. Current Status By Area

| Area | Status | Notes |
|---|---|---|
| Local MVP testability | **HIGH** | E2E suite passes. Integration tests cover auth, RLS, RCSA, search, evidence, audit failure, ABAC denial. |
| Authentication | **MVP FIXED** | Local JWT issuer/validator exists. Production SSO/MFA remains later. |
| Tenant isolation | **MVP FIXED** | `set_config('app.current_tenant', ...)` on dedicated connection per request. Cross-tenant test coverage exists. |
| Full-text search | **MVP FIXED** | Triggers auto-populate `search_vector` on insert/update. Backfill on bootstrap. `/search` and list endpoints use `websearch_to_tsquery`. |
| Backend tests | **MVP FIXED** | Unit test for JWT + PostgreSQL-backed integration test for full vertical slice. |
| Pagination/filtering | **PARTIALLY FIXED** | Implemented on `/risks`, `/controls`, `/issues`. Other list endpoints (`/obligations`, `/findings`, `/audit-tests`, `/evidence`, `/relationships`, `/tasks`, `/events`) still return unpaginated arrays. |
| Event/outbox reliability | **PARTIAL** | Background relay with retry counting; production worker/dead-letter remains later. |
| OpenAPI | **PARTIAL** | 46 paths documented with parameters; full request/response schemas and contract tests remain. |
| Object detail UX | **MVP FIXED** | 7 detail types using shared `ObjectDetailShell`. Action Plan detail is embedded within Issue/Finding (no standalone route). |
| Frontend query/routing architecture | **MVP FIXED** | React Router + TanStack Query fully operational. 7 detail routes live. Legacy views in catch-all route. |
| Module dashboards | **PARTIALLY FIXED** | Backend endpoints exist for 4 modules. Frontend hooks for module dashboards not yet added (only executive dashboard hook exists). |
| Evidence workflow | **MVP FIXED** | Evidence URL issuance/reuse available. Binary checksum verification and virus scanning remain later. |
| OpenTelemetry tracing | **PARTIALLY FIXED** | SDK wired, HTTP/DB spans, stdout exporter. No OTLP/Jaeger exporter, no Grafana dashboards, telemetry shutdown not called in graceful shutdown. |

---

## 4. Remaining Work

### P1 — Release Hardening

1. **Replace local demo JWT with production SSO/MFA integration.** `auth.go` still uses HMAC-SHA256 with hardcoded fallback secret.
2. **Add full OpenAPI request/response schemas and contract tests.** 46 paths documented but schemas are minimal. No Schemathesis/Dredd/Prism tests.
3. **Add `sqlc` or equivalent typed database access.** All DB access remains hand-written string SQL.
4. **Complete OpenTelemetry production hardening.** Add OTLP/Jaeger exporter (not just stdout). Wire `telemetryShutdown` into graceful shutdown. Add Grafana dashboard JSON and alerting rules.
5. **Extend pagination to remaining list endpoints.** `/obligations`, `/findings`, `/audit-tests`, `/evidence`, `/relationships`, `/tasks`, `/events` still unpaginated.
6. **Add runtime DB-role hardening.** No dedicated non-owner DB roles (e.g., `app_readonly`, `app_writer`) or `SET ROLE` enforcement.

### P2 — Product Breadth And Architecture

7. **Add frontend hooks and pages for module dashboards.** Backend endpoints exist but frontend only consumes `/dashboard/executive`.
8. **Add standalone Action Plan detail page.** Currently embedded in Issue/Finding detail.
9. **Extract shared UI primitives into `packages/ui`.** All components still live in `apps/web/src/components/` and `pages/`.
10. **Add workflow-template layer.** Tasks are still hardcoded inline (e.g., `handleFailAuditTest` inserts `task-action-plan` with hardcoded title).
11. **Add real file upload confirmation.** Evidence endpoints issue presigned-style URLs but no binary upload verification or checksum validation on receipt.

### P3 — Scale And Operations

12. **Add load tests.** No k6, Artillery, Locust, or Go load test files.
13. **Add pre-commit hooks and workspace orchestration.** No `.pre-commit-config.yaml`, Husky, lint-staged, or root-level test/lint orchestration.
14. **Add feature flags.** No feature flag system for demo-only behaviors.
15. **Add API gateway/BFF scaffolding.** No `services/gateway/` or BFF code.
16. **Add `.env.example`.** No committed example environment file.

---

## 5. New Issues Found

1. **Telemetry shutdown not called during graceful shutdown.** `main.go` stores `telemetryShutdown` in `App` but never invokes it on `SIGTERM`. The shutdown function should be called after `server.Shutdown`.
2. **Pagination inconsistency.** Only 3 of ~10 list endpoints support pagination. API consumers will experience inconsistent response shapes (some paginated `{data, meta}`, some plain arrays).
3. **No frontend dashboard consumption.** Backend module dashboards (`/dashboard/risk`, etc.) are built but the frontend `useApi.ts` only exposes `useDashboard` for the executive endpoint.

---

## 6. Acceptance Position

The MVP remains ready for meaningful local acceptance testing. A tester can:

1. Sign in through local demo JWT auth.
2. Switch personas.
3. Submit RCSA and observe control/risk/compliance impact.
4. Reuse evidence and issue upload/download URLs.
5. Fail an audit test and see findings, issues, actions, dashboard changes, and ledger events.
6. Verify ABAC denial behavior and eventing.
7. Inspect **7 object detail pages** (Control, Risk, Obligation, Evidence, Audit Test, Finding, Issue) through shared object-shell tabs.
8. Search objects with PostgreSQL full-text search.
9. Navigate to paginated, sortable, filterable list views for risks, controls, and issues.

**Conclusion:** P0 blockers remain cleared. P1/P2 work is progressing well — pagination, modular routing, expanded object shell, and module dashboards are now in place. The remaining items are production hardening (SSO, sqlc, OTEL exporter, contract tests) and product breadth (workflow templates, `packages/ui`, file upload verification, load tests).

---

## 7. Quick Reference: Key Files

| Concern | Files |
|---|---|
| Pagination | `services/api/internal/platform/pagination.go`, `handlers.go` (lines 267-366, 406-508, 912-1010) |
| Dashboards | `services/api/internal/platform/dashboard_handlers.go` |
| OpenTelemetry | `services/api/internal/platform/telemetry.go`, `app.go` (lines 86-90, 205) |
| Object Detail Shell | `apps/web/src/components/ObjectDetailShell.tsx` |
| Detail Pages | `apps/web/src/pages/{Control,Risk,Obligation,Evidence,AuditTest,Finding,Issue}DetailPage.tsx` |
| Frontend API Hooks | `apps/web/src/hooks/useApi.ts` |
| Auth | `services/api/internal/platform/auth.go` |
| Tests | `services/api/internal/platform/app_test.go` |
| OpenAPI | `api-specs/nexusgrc.openapi.yaml` |

*End of Report*
