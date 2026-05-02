# Unified GRC Platform — Development Efficiency & Architecture Improvements

**Version:** 1.0  
**Status:** Superseded by `Project Docs/unified_grc_PRD.md`  
**Purpose:** Complement the Unified GRC PRD with concrete technical decisions, development acceleration patterns, and implementation guidance to improve engineering velocity, reduce rework, and de-risk the MVP build.

> Note: The accepted concepts from this document have been integrated into `Project Docs/unified_grc_PRD.md`, which is now the single source of truth for product, architecture, and implementation direction. Keep this document only as historical input unless the PRD explicitly references it.

---

## Table of Contents

1. [Executive Summary](#1-executive-summary)
2. [Pragmatic MVP Slicing Strategy](#2-pragmatic-mvp-slicing-strategy)
3. [Concrete Architecture Decisions](#3-concrete-architecture-decisions)
4. [Data Model & Persistence Improvements](#4-data-model--persistence-improvements)
5. [API & Contract-First Development](#5-api--contract-first-development)
6. [Event-Driven Architecture Patterns](#6-event-driven-architecture-patterns)
7. [Multi-Tenancy Strategy](#7-multi-tenancy-strategy)
8. [Authorization Implementation](#8-authorization-implementation)
9. [Evidence & File Handling](#9-evidence--file-handling)
10. [Search & Indexing Strategy](#10-search--indexing-strategy)
11. [Frontend Architecture & Development](#11-frontend-architecture--development)
12. [Testing Strategy](#12-testing-strategy)
13. [Local Development & DevEx](#13-local-development--devex)
14. [CI/CD & Deployment Pipeline](#14-cicd--deployment-pipeline)
15. [Observability & Operations](#15-observability--operations)
16. [Development Accelerators](#16-development-accelerators)
17. [Killer Demo Fast-Track](#17-killer-demo-fast-track)
18. [Risk Mitigation for Development](#18-risk-mitigation-for-development)

---

## 1. Executive Summary

The PRD defines an ambitious, correct, and commercially viable product. This document translates that product vision into **actionable engineering guidance** that will:

- **Reduce time-to-demo by 30-40%** through aggressive vertical slicing and seed-data automation.
- **Prevent module siloing** through strict contract-first APIs, shared libraries, and automated cross-module integration tests.
- **De-risk the graph and event layers** by starting with in-PostgreSQL patterns and evolving to dedicated stores only when query patterns justify the operational cost.
- **Enable parallel team development** via monorepo boundaries, generated contracts, and mocked downstream services.

This is not a replacement for the PRD. It is the **engineering companion** that makes the PRD buildable.

---

## 2. Pragmatic MVP Slicing Strategy

The PRD proposes Phase 0A-0C followed by Phase 1-3. For engineering velocity, restructure the first 12 weeks as **vertical slices** that each produce a working, demoable increment.

### Recommended Sprint Structure (12-Week MVP)

| Week | Theme | Deliverable | Why This Order |
|------|-------|-------------|----------------|
| 1-2 | **Skeleton & Contracts** | Monorepo, CI/CD, OpenAPI specs for Risk/Control/Obligation, local Docker Compose stack, tenant/user/role APIs, seed data framework. | Every subsequent week depends on this. |
| 3-4 | **Control Plane** | Control CRUD, lifecycle, effectiveness, basic relationship storage (PostgreSQL JSONB), control-to-risk linking, control-to-obligation mapping, basic authz checks. | Control is the shared primitive. Build it first. |
| 5-6 | **Risk & RCSA** | Risk register, scoring, RCSA template and submission, issue creation from failed RCSA, risk dashboards. | Demonstrates control-to-risk impact. |
| 7-8 | **Compliance & Gaps** | Obligation library, obligation-to-control mapping with approval, compliance assessment, gap detection, gap-to-issue creation. | Demonstrates control-to-obligation impact. |
| 9-10 | **Audit Lifecycle** | Audit universe, engagement creation, test procedures, findings, finding-to-issue creation, audit dashboards. | Demonstrates control-to-audit impact. |
| 11-12 | **Integration & Demo** | Cross-module dashboards, event ledger visibility, killer demo data set, end-to-end automation tests, performance baseline. | Proves the unified value proposition. |

### Key Slicing Principle

**Build one complete user journey end-to-end before adding breadth.**

Do not build "all of Risk" then "all of Compliance." Instead, build the ability to create a control, link it to one risk and one obligation, change its effectiveness, and see the impact. Then expand.

---

## 3. Concrete Architecture Decisions

The PRD lists options (Neo4j vs Neptune, EventStoreDB vs Kafka, SpiceDB vs OPA). Make these decisions **now** to unblock development.

### 3.1 Recommended Stack for MVP 1.0

| Layer | Technology | Rationale |
|-------|------------|-----------|
| **Container Platform** | Docker Compose (local) → AWS EKS (prod) | Start simple. EKS is the target but do not spend week 1 on Kubernetes. |
| **Transactional DB** | PostgreSQL 15+ | Single source of operational truth. JSONB handles custom fields. Excellent tenant isolation support. |
| **Graph Layer** | **PostgreSQL + application layer** for MVP. Defer Neo4j/Neptune to post-MVP unless performance tests fail. | Most MVP relationship queries are 1-3 hops (control → risks → issues). Recursive CTEs in PostgreSQL handle this elegantly up to tens of thousands of rows. Avoid operational complexity of a second database for the MVP. |
| **Event Store** | **PostgreSQL append-only table** for MVP. Defer EventStoreDB/Kafka to post-MVP. | An `events` table with JSONB payload, partitioned by tenant and date, satisfies MVP audit requirements. Add Kafka only when real-time projections or external integrations demand it. |
| **Event Distribution** | **In-process pub/sub** for MVP. Async workers via PostgreSQL `LISTEN/NOTIFY` or simple polling. | Keeps infrastructure minimal. Replace with Kafka when moving to multi-service. |
| **Authorization** | **Casbin** or **Oso** for MVP. Defer SpiceDB/OPA to post-MVP. | Both are embeddable, support RBAC + ABAC, and run in-process. SpiceDB requires a separate cluster; OPA is excellent but adds sidecar complexity. Casbin is widely used in Go/Node and stores policies in PostgreSQL. |
| **Backend** | **Go** (core services) + **Node.js/TypeScript** (API Gateway/BFF) | Go for performance-critical domain services. Node/TypeScript for frontend-aligned BFF and rapid API iteration. |
| **API Style** | **OpenAPI/REST** for all MVP APIs. Defer GraphQL to post-MVP. | REST is universally understood by enterprise integrations. GraphQL adds tooling and caching complexity. The BFF can perform query aggregation if needed. |
| **Frontend** | **React + TypeScript + TanStack Query + Tailwind CSS** | Standard, well-documented, enterprise-friendly. TanStack Query handles server-state caching elegantly. |
| **Search** | **PostgreSQL full-text search (tsvector)** for MVP. Defer Elasticsearch/OpenSearch to post-MVP. | Good enough for MVP object search. Add dedicated search when scaling beyond ~100k records per tenant. |
| **Evidence Storage** | **MinIO** (local) → **AWS S3 + Object Lock** (prod) | MinIO is S3-compatible and runs in Docker Compose locally. Zero code changes when moving to S3. |

### 3.2 Architecture Decision Records (ADRs) to Write Immediately

Create an `adr/` folder in the repo. Write these five ADRs before writing production code:

1. **ADR-001:** PostgreSQL as the sole persistence store for MVP 1.0 (with explicit criteria for graph/event store extraction).
2. **ADR-002:** Go + Node.js/TypeScript polyglot backend (with service boundary definitions).
3. **ADR-003:** Casbin/Oso for embedded authorization (with migration path to SpiceDB/OPA).
4. **ADR-004:** Monorepo with pnpm/npm workspaces and Go modules (with package boundary rules).
5. **ADR-005:** Event table pattern over dedicated event store for MVP (with performance thresholds for extraction).

---

## 4. Data Model & Persistence Improvements

### 4.1 Unified ID Strategy

**Decision:** Use **ULIDs** (Universally Unique Lexicographically Sortable Identifiers) for all primary keys.

**Why:**
- Sortable by time (unlike UUID v4), which improves index locality and debugging.
- URL-safe and readable.
- No coordination required across services.

**Implementation:**
- Go: `github.com/oklog/ulid/v2`
- Node.js: `ulid` npm package
- Database: Store as `CHAR(26)` or `BYTEA` (16 bytes binary).

### 4.2 Multi-Tenant Row-Level Security (RLS)

**Decision:** Use PostgreSQL **Row-Level Security (RLS)** policies for tenant isolation.

**Schema pattern:**

```sql
-- Every table has a tenant_id column
ALTER TABLE controls ADD COLUMN tenant_id UUID NOT NULL;

-- Enable RLS
ALTER TABLE controls ENABLE ROW LEVEL SECURITY;

-- Create policy
CREATE POLICY tenant_isolation ON controls
  USING (tenant_id = current_setting('app.current_tenant')::UUID);
```

**Benefits:**
- Tenant isolation enforced at the database level, not just application level.
- Prevents accidental cross-tenant leaks in ad-hoc queries, migrations, and reporting.
- Simplifies authorization logic: set the tenant context on connection and query normally.

**Application responsibility:**
- Every DB connection must set `app.current_tenant` before querying.
- A middleware or connection pool wrapper must enforce this.

### 4.3 Soft Deletes & Temporal Queries

**Decision:** All core tables implement **soft deletes** with `deleted_at` timestamp and **temporal versioning** with `valid_from` / `valid_to`.

**Pattern:**

```sql
CREATE TABLE controls (
  id ULID PRIMARY KEY,
  tenant_id UUID NOT NULL,
  title TEXT NOT NULL,
  status TEXT NOT NULL,
  effective_rating TEXT,
  valid_from TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  valid_to TIMESTAMPTZ,          -- NULL means currently valid
  deleted_at TIMESTAMPTZ,         -- Soft delete
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  created_by ULID NOT NULL,
  updated_by ULID NOT NULL,
  version INTEGER NOT NULL DEFAULT 1  -- Optimistic locking
);
```

**Temporal query support:**
```sql
-- Point-in-time query
SELECT * FROM controls
WHERE tenant_id = '...'
  AND id = '...'
  AND valid_from <= '2025-03-31'
  AND (valid_to IS NULL OR valid_to > '2025-03-31')
  AND deleted_at IS NULL;
```

**Benefits:**
- Supports PRD requirement for point-in-time reporting without a separate historical store.
- Soft deletes prevent accidental data loss and support recovery workflows.
- Optimistic locking (`version`) prevents lost updates in concurrent editing scenarios.

### 4.4 Relationship Storage Pattern

**Decision:** Store relationships in a **unified `relationships` table** in PostgreSQL, not in separate join tables.

**Schema:**

```sql
CREATE TABLE relationships (
  id ULID PRIMARY KEY,
  tenant_id UUID NOT NULL,
  source_id ULID NOT NULL,
  source_type TEXT NOT NULL,      -- 'Control', 'Risk', 'Obligation', etc.
  target_id ULID NOT NULL,
  target_type TEXT NOT NULL,
  relationship_type TEXT NOT NULL, -- 'MITIGATED_BY', 'SATISFIES', 'TESTED_BY', etc.
  status TEXT NOT NULL DEFAULT 'ACTIVE', -- ACTIVE, PENDING, REJECTED
  metadata JSONB,                 -- Flexible attributes per relationship type
  approved_by ULID,
  approved_at TIMESTAMPTZ,
  effective_from TIMESTAMPTZ DEFAULT NOW(),
  effective_to TIMESTAMPTZ,
  evidence_refs JSONB,            -- Array of evidence IDs
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  created_by ULID NOT NULL,
  version INTEGER NOT NULL DEFAULT 1
);

-- Index for graph traversal
CREATE INDEX idx_rel_source ON relationships(tenant_id, source_id, source_type, status);
CREATE INDEX idx_rel_target ON relationships(tenant_id, target_id, target_type, status);
CREATE INDEX idx_rel_type ON relationships(tenant_id, relationship_type, status);
```

**Benefits:**
- Single query pattern for all relationships (simpler repository code).
- Metadata JSONB allows per-relationship-type attributes without schema migrations.
- Easy to project into a graph database later if needed.
- Supports temporal validity and approval status natively.

### 4.5 Custom Fields Foundation

**Decision:** Implement custom fields via **JSONB** with a `custom_fields` JSONB column on core tables, plus a `field_definitions` registry table.

**Schema:**

```sql
CREATE TABLE field_definitions (
  id ULID PRIMARY KEY,
  tenant_id UUID NOT NULL,
  entity_type TEXT NOT NULL,      -- 'Control', 'Risk', etc.
  field_name TEXT NOT NULL,
  field_type TEXT NOT NULL,       -- 'TEXT', 'NUMBER', 'DATE', 'SELECT', 'MULTI_SELECT'
  options JSONB,                  -- For SELECT/MULTI_SELECT
  required BOOLEAN DEFAULT FALSE,
  default_value JSONB,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Example: Control table has custom_fields JSONB
-- Validation happens in application layer against field_definitions
```

**Benefits:**
- No table schema changes for tenant-specific custom fields.
- Field definitions provide enough metadata for UI generation and validation.
- JSONB indexing (`GIN`) supports filtering on custom fields.

---

## 5. API & Contract-First Development

### 5.1 OpenAPI as the Source of Truth

**Decision:** Define **all APIs in OpenAPI 3.1** before implementing backend or frontend.

**Structure:**

```
api-specs/
  common/
    schemas.yaml       # Shared types: ULID, TenantID, AuditMetadata, Error
    parameters.yaml    # Pagination, filtering, tenant headers
  risks/
    paths.yaml         # /risks, /risks/{id}, /risks/{id}/link-control
    schemas.yaml       # Risk, RiskCreate, RiskScore, etc.
  controls/
    paths.yaml
    schemas.yaml
  obligations/
    paths.yaml
    schemas.yaml
  audits/
    paths.yaml
    schemas.yaml
  issues/
    paths.yaml
    schemas.yaml
  evidence/
    paths.yaml
    schemas.yaml
  workflow/
    paths.yaml
    schemas.yaml
  events/
    paths.yaml
    schemas.yaml
```

**Benefits:**
- Frontend and backend teams can work in parallel from day 1.
- Auto-generated TypeScript types for frontend (`openapi-typescript`).
- Auto-generated Go structs and server stubs (`oapi-codegen`).
- Auto-generated API documentation (Swagger UI / Redoc).
- Mock servers for frontend development (`prism` or `mockoon`).

### 5.2 Standard API Patterns

Enforce these patterns across all APIs:

**Request/Response Envelope:**
```json
{
  "data": { ... },
  "meta": {
    "requestId": "01H...",
    "timestamp": "2025-01-15T10:30:00Z"
  }
}
```

**List Response:**
```json
{
  "data": [ ... ],
  "pagination": {
    "page": 1,
    "pageSize": 25,
    "totalCount": 150,
    "totalPages": 6
  },
  "meta": { ... }
}
```

**Error Response (RFC 7807 Problem Details):**
```json
{
  "type": "https://api.grc.platform/errors/validation-failed",
  "title": "Validation Failed",
  "status": 400,
  "detail": "The request body contains invalid fields.",
  "instance": "/risks",
  "errors": [
    { "field": "title", "message": "Title is required", "code": "required" }
  ]
}
```

**Benefits:**
- Predictable integration experience.
- Standardized logging and monitoring.
- Easy to build generic error handlers in frontend.

### 5.3 Bulk Operations

The PRD mentions bulk import but does not specify API patterns. Add dedicated bulk endpoints:

- `POST /bulk/controls` — Create multiple controls in one transaction.
- `POST /bulk/relationships` — Create multiple relationships.
- `POST /imports/controls` — CSV/Excel import with validation preview.

**Bulk response pattern:**
```json
{
  "data": {
    "successful": 45,
    "failed": 3,
    "errors": [
      { "row": 12, "field": "controlType", "message": "Invalid value 'AUTO'" }
    ]
  }
}
```

**Implementation:** Use PostgreSQL `COPY` for large imports (thousands of rows) and application-layer validation for smaller batches.

---

## 6. Event-Driven Architecture Patterns

### 6.1 Event Table Schema

Since we are using PostgreSQL for the event store in MVP, define a robust `events` table:

```sql
CREATE TABLE events (
  id ULID PRIMARY KEY,
  tenant_id UUID NOT NULL,
  event_type TEXT NOT NULL,           -- 'ControlCreated', 'ControlEffectivenessChanged'
  aggregate_id ULID NOT NULL,         -- The entity this event belongs to
  aggregate_type TEXT NOT NULL,       -- 'Control', 'Risk', etc.
  actor_id ULID NOT NULL,             -- User who triggered the event
  actor_role TEXT,
  timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  correlation_id UUID NOT NULL,       -- Trace a request across services
  causation_id ULID,                  -- Previous event that caused this one
  payload JSONB NOT NULL,
  source_ip INET,
  policy_decision_id ULID,            -- Reference to authz decision log
  workflow_instance_id ULID,
  before_hash TEXT,                   -- Hash of entity before change
  after_hash TEXT,                    -- Hash of entity after change
  signature TEXT                      -- Future: cryptographic signature
);

-- Indexes for query patterns
CREATE INDEX idx_events_aggregate ON events(tenant_id, aggregate_type, aggregate_id, timestamp DESC);
CREATE INDEX idx_events_type ON events(tenant_id, event_type, timestamp DESC);
CREATE INDEX idx_events_correlation ON events(correlation_id);
```

### 6.2 Event Publishing Pattern

**Decision:** Use the **Transactional Outbox** pattern for reliable event publishing.

**Pattern:**
1. Business logic writes to the operational table AND inserts into `events` table in a single database transaction.
2. A separate **event relay** process polls the `events` table and publishes to subscribers (in-process handlers, async workers, or future Kafka).
3. Mark events as `published` after successful delivery.

**Why:** Prevents the "dual write" problem (database commit succeeds but event publish fails).

### 6.3 Event Consumers & Projections

For MVP, define three types of consumers:

1. **Synchronous in-process handlers:** Update denormalized read models immediately (e.g., dashboard counters).
2. **Asynchronous job workers:** Handle heavy side effects (email notifications, evidence access logging, report generation).
3. **Audit log projection:** Materialized view or simple query layer over the `events` table.

**Example: Control effectiveness changed**
```
Event: ControlEffectivenessChanged
  ↓
Handlers:
  1. Update control read model (sync)
  2. Recalculate related risk residual scores (async worker)
  3. Update control health dashboard projection (async worker)
  4. Create notification for control owner if ineffective (async worker)
  5. Write to event ledger (already done via outbox)
```

---

## 7. Multi-Tenancy Strategy

### 7.1 Tenant Isolation Model

**Decision:** **Shared database, shared schema** with `tenant_id` RLS isolation for MVP.

**Rationale:**
- Fastest to implement and operate.
- Lowest infrastructure cost per tenant.
- Single-tenant deployments (future requirement) can be achieved via separate database connections without code changes.

**Schema additions:**
```sql
CREATE TABLE tenants (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name TEXT NOT NULL,
  slug TEXT UNIQUE NOT NULL,
  status TEXT NOT NULL DEFAULT 'ACTIVE',
  config JSONB,                     -- Tenant-specific settings
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### 7.2 Tenant Context Propagation

**Implementation:**
- API Gateway extracts tenant from subdomain (`tenant-a.grc.platform`) or header (`X-Tenant-ID`).
- Gateway validates tenant existence and status.
- Tenant ID is propagated to all downstream services via request context.
- Database connection pool sets RLS `app.current_tenant` before each query.

### 7.3 Data Migration Path to Single-Tenant

When a strategic customer requires single-tenant deployment:
1. Extract tenant data: `pg_dump --data-only --where "tenant_id = '...'"`.
2. Restore to dedicated PostgreSQL instance.
3. Application code remains unchanged (it already uses `tenant_id`).
4. Update connection pool to skip RLS or use a dedicated pool per tenant.

---

## 8. Authorization Implementation

### 8.1 Policy Structure (Casbin Example)

**Model file:**
```ini
[request_definition]
r = sub, dom, obj, act

[policy_definition]
p = sub, dom, obj, act, eft

[role_definition]
g = _, _, _
g2 = _, _, _

[policy_effect]
e = some(where (p.eft == allow)) && !some(where (p.eft == deny))

[matchers]
m = g(r.sub, p.sub, r.dom) && g2(r.obj, p.obj, r.dom) && r.dom == p.dom && r.act == p.act || r.sub == "superadmin"
```

**Policy examples:**
```csv
# Role inheritance
p, role:auditor, *, finding, read, allow
p, role:auditor, *, engagement:assigned, read, allow
p, role:auditor, *, engagement:assigned, edit, allow
p, role:control_owner, *, control:owned, read, allow
p, role:control_owner, *, control:owned, edit, allow

# ABAC: deny cross-region access
deny, role:auditor, *, finding:region_b, read, deny
```

### 8.2 Authorization Middleware

Every API request flows through:
1. **Authentication:** Validate JWT/token, extract user ID and roles.
2. **Tenant Resolution:** Extract and validate tenant.
3. **Resource Loading:** Load the target object (with tenant isolation).
4. **Attribute Enrichment:** Add dynamic attributes (ownership, assignment, region, workflow state).
5. **Policy Check:** Ask Casbin/Oso for decision.
6. **Audit:** Log authorization decision (allow or deny) to event ledger.
7. **Request Handling:** Proceed or return 403.

### 8.3 Permission-Aware APIs

All list endpoints must automatically filter by permissions:

```sql
-- Instead of:
SELECT * FROM controls WHERE tenant_id = '...';

-- The repository layer builds:
SELECT * FROM controls
WHERE tenant_id = '...'
  AND (owner_id = 'current_user' OR business_unit_id IN ('allowed_bu_1', 'allowed_bu_2'))
  AND status != 'ARCHIVED';  -- Based on role permissions
```

**Implementation:** Build a **query modifier** that intercepts repository queries and injects permission filters based on the current user's resolved permissions.

---

## 9. Evidence & File Handling

### 9.1 Evidence Metadata vs. File Storage

**Separation of concerns:**
- **Metadata:** Stored in PostgreSQL (`evidence` table).
- **File content:** Stored in S3/MinIO with a content-addressable key.

**Evidence table:**
```sql
CREATE TABLE evidence (
  id ULID PRIMARY KEY,
  tenant_id UUID NOT NULL,
  title TEXT NOT NULL,
  description TEXT,
  file_name TEXT NOT NULL,
  file_size BIGINT NOT NULL,
  mime_type TEXT NOT NULL,
  storage_key TEXT NOT NULL,        -- S3/MinIO object key
  storage_bucket TEXT NOT NULL,
  checksum TEXT NOT NULL,           -- SHA-256 for integrity
  uploaded_by ULID NOT NULL,
  uploaded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  version INTEGER NOT NULL DEFAULT 1,
  sensitivity TEXT NOT NULL DEFAULT 'INTERNAL',
  retention_tag TEXT,
  legal_hold BOOLEAN DEFAULT FALSE,
  approval_status TEXT DEFAULT 'PENDING',
  expires_at TIMESTAMPTZ,
  related_objects JSONB             -- [{ objectType, objectId }]
);
```

### 9.2 Upload Flow

1. Client requests **presigned upload URL** from API: `POST /evidence/upload-request`.
2. API generates presigned URL (valid for 15 minutes) and creates an `evidence` record in `PENDING_UPLOAD` status.
3. Client uploads file directly to S3/MinIO (bypassing API servers for large files).
4. Client notifies API of completion: `POST /evidence/{id}/confirm-upload`.
5. API validates checksum, updates status to `UPLOADED`, emits `EvidenceUploaded` event.

**Benefits:**
- API servers are not bottlenecked by file uploads.
- Supports resumable uploads and large files.
- Direct-to-storage is more cost-efficient.

### 9.3 Download & Access Logging

1. Client requests download: `GET /evidence/{id}/download`.
2. API checks authorization (ABAC: sensitivity, ownership, assignment).
3. API generates **presigned download URL** (valid for 5 minutes).
4. API writes `EvidenceDownloaded` event to ledger (who, what, when, why).
5. Client downloads directly from S3/MinIO.

### 9.4 Versioning

When a new version is uploaded:
1. Create new S3 object with version suffix in key.
2. Update `evidence` record: increment `version`, update `storage_key`, preserve previous version metadata in `version_history` JSONB.
3. Emit `EvidenceVersionCreated` event.

---

## 10. Search & Indexing Strategy

### 10.1 PostgreSQL Full-Text Search (MVP)

**Implementation:**
```sql
-- Add search vector column
ALTER TABLE controls ADD COLUMN search_vector TSVECTOR;

-- Create GIN index
CREATE INDEX idx_controls_search ON controls USING GIN(search_vector);

-- Update trigger
CREATE OR REPLACE FUNCTION update_control_search_vector()
RETURNS TRIGGER AS $$
BEGIN
  NEW.search_vector :=
    setweight(to_tsvector('english', COALESCE(NEW.title, '')), 'A') ||
    setweight(to_tsvector('english', COALESCE(NEW.description, '')), 'B');
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
```

**API:**
```
GET /controls?search="payment approval"&status=ACTIVE&page=1&pageSize=25
```

### 10.2 Unified Search Endpoint

Add a cross-module search endpoint:
```
GET /search?q="vendor payment"&types=Control,Risk,Finding&page=1
```

**Implementation:** Use PostgreSQL `UNION ALL` across module tables with `search_vector` columns, filtered by tenant and permissions.

### 10.3 Future: Dedicated Search

When search performance degrades (monitor query time > 2 seconds consistently):
1. Add **OpenSearch/Elasticsearch** cluster.
2. Build an **index projection worker** that consumes events and updates the search index.
3. Search API queries OpenSearch for results, then enriches with PostgreSQL for permission filtering.

---

## 11. Frontend Architecture & Development

### 11.1 Monorepo Frontend Structure

```
packages/
  ui/                    # Shared React component library (Storybook)
  api-client/            # Auto-generated from OpenAPI specs
  auth/                  # Auth context, permission hooks, route guards
  state/                 # Shared state utilities (Zustand)
apps/
  web/                   # Main web application
    src/
      modules/
        risk/            # Risk module pages, components, hooks
        control/         # Control module pages, components, hooks
        compliance/      # Compliance module pages, components, hooks
        audit/           # Audit module pages, components, hooks
        shared/          # Cross-module components (relationship panel, timeline, evidence panel)
      components/        # Truly global components (layout, navigation)
      hooks/             # Global hooks (useTenant, usePermissions, useSearch)
      lib/               # Utilities, API client initialization
```

### 11.2 State Management Strategy

**Decision:** Use **TanStack Query (React Query)** for server state and **Zustand** for client/UI state.

**Why:**
- TanStack Query handles caching, background refetching, optimistic updates, and deduplication automatically.
- Zustand is minimal and effective for UI-only state (sidebar open, active filters, modal state).
- Avoid Redux boilerplate; avoid Context API for high-frequency updates.

### 11.3 Real-Time Updates

**Decision:** Use **Server-Sent Events (SSE)** for real-time dashboard and notification updates. Defer WebSockets to post-MVP.

**Why:** SSE is simpler to implement (HTTP-based, automatic reconnection, works through most proxies), and MVP only needs server → client pushes (notifications, dashboard updates).

**Endpoint:**
```
GET /events/stream
```

**Frontend:** Use `EventSource` API or `@microsoft/fetch-event-source` for better control.

### 11.4 Cross-Module UI Components

Build these shared components early (Week 1-2) to enforce UX consistency:

1. **Object Detail Page Shell** — Header (title + status badge), metadata grid, tab navigation.
2. **Relationship Panel** — Generic component that accepts `objectType` and `objectId`, fetches related entities, and renders cards/links.
3. **Timeline / Activity Feed** — Consumes events API, renders human-readable activity.
4. **Evidence Side Panel** — Slide-out panel for uploading/linking evidence to any object.
5. **Workflow Status Banner** — Reads workflow state, renders current step and actions.
6. **Task Inbox Widget** — Shows assigned tasks across all modules with filtering.
7. **Impact Analysis View** — Visualizes 1-2 hops of relationships from a selected object.

### 11.5 Permission-Aware UI

Implement a `usePermission` hook:

```typescript
const { can, cannot } = usePermission();

if (can('edit', 'Control', controlId)) { ... }
if (cannot('download', 'Evidence', evidenceId)) { ... }
```

**Implementation:**
- Load user's permission set at login (cached in Zustand).
- For object-specific permissions (e.g., "can edit THIS control"), query a lightweight `GET /permissions/check?resource=...&action=...` endpoint.
- Hide or disable UI elements based on permissions (never rely on UI alone for security).

---

## 12. Testing Strategy

### 12.1 Testing Pyramid

| Level | Tool | Scope | Target Coverage |
|-------|------|-------|-----------------|
| **Unit** | Go: `testing` + `testify`. TS: `vitest` | Individual functions, utilities, domain logic | 80%+ |
| **Integration** | Go: `dockertest` or `testcontainers-go`. TS: `vitest` + `msw` | Repository layer (with real PostgreSQL), API handlers (with mocked auth) | 70%+ |
| **Contract** | `schemathesis` or `dredd` | Auto-generated tests from OpenAPI specs | Run in CI for every spec change |
| **E2E** | **Playwright** | Full user journeys (killer demo flow) | 5-10 critical paths |
| **Load** | `k6` | Bulk import, search, dashboard load | Before each release |

### 12.2 Critical E2E Tests

Automate these journeys in Playwright:

1. **Killer Demo Flow:** Create process → Create risk → Link controls → Map obligations → Launch RCSA → Rate ineffective → Verify risk increase → Create audit → Fail test → Verify finding → Verify issue → Check dashboard.
2. **Authorization Flow:** Log in as auditor → Attempt to access cross-region finding → Verify 403 → Verify event logged.
3. **Evidence Reuse Flow:** Upload evidence to control → Auditor views test → Links same evidence → Verify reuse log.
4. **Bulk Import Flow:** Upload CSV with 1 valid + 1 invalid control → Verify preview shows error → Import valid row → Verify control created + import event.

### 12.3 Cross-Module Integration Tests

These are the most important tests for preventing silos:

```go
// Pseudo-test
func TestControlFailureImpactsRiskAndCompliance(t *testing.T) {
  ctx := testContext(tenantID)
  
  // Setup
  risk := createRisk(ctx, "Vendor Payment Risk")
  control := createControl(ctx, "Duplicate Invoice Detection")
  obligation := createObligation(ctx, "Anti-Fraud Policy")
  linkControlToRisk(ctx, control.ID, risk.ID)
  linkControlToObligation(ctx, control.ID, obligation.ID)
  
  // Action
  markControlIneffective(ctx, control.ID)
  
  // Assert
  assertRiskFlagged(ctx, risk.ID)
  assertObligationFlagged(ctx, obligation.ID)
  assertFindingCreated(ctx, control.ID)
  assertIssueCreated(ctx, control.ID)
  assertEventEmitted(ctx, "ControlEffectivenessChanged")
  assertEventEmitted(ctx, "FindingCreated")
  assertDashboardUpdated(ctx, "ControlHealth")
}
```

Run these in CI on every pull request.

---

## 13. Local Development & DevEx

### 13.1 One-Command Local Stack

Provide a `docker-compose.yml` that spins up:
- PostgreSQL 15 (with pgAdmin or similar for browsing)
- MinIO (S3-compatible evidence storage)
- Redis (caching and session store — optional for MVP but recommended)
- Mailpit (email capture for testing notifications)
- All backend services
- Vite dev server for frontend

**Command:**
```bash
docker compose up --build
```

**Access:**
- App: http://localhost:3000
- API Docs: http://localhost:8080/docs
- Mailpit: http://localhost:8025
- MinIO Console: http://localhost:9001

### 13.2 Database Migrations

**Tool:** `golang-migrate` (Go services) or `node-pg-migrate` (Node services). Prefer one tool for consistency.

**Convention:**
```
migrations/
  001_create_tenants.up.sql
  001_create_tenants.down.sql
  002_create_users.up.sql
  ...
```

**Dev workflow:**
1. Developer writes migration.
2. Migration runs automatically on `docker compose up`.
3. Migrations are tested in CI before merge.

### 13.3 Seed Data for Development

Create a `seed/` directory with:
- `demo-tenant.sql` — Creates the demo tenant.
- `demo-users.sql` — Creates users for each persona (CRO, Compliance Officer, Auditor, etc.).
- `demo-vendor-payment.sql` — Pre-creates the killer demo objects (process, risk, controls, obligations).

**Command:**
```bash
make seed  # Resets DB and loads demo data
```

**Benefits:** Every developer and stakeholder can see the killer demo immediately after `docker compose up`.

### 13.4 Hot Reload

- **Go:** Use `air` or `cosmtrek/air` for auto-rebuild on save.
- **Node.js:** Use `tsx` or `nodemon`.
- **Frontend:** Vite provides HMR out of the box.

### 13.5 API Client Generation in Watch Mode

Add a script that regenerates TypeScript API clients whenever OpenAPI specs change:

```bash
# package.json script
"watch:api": "chokidar 'api-specs/**/*.yaml' -c 'openapi-typescript api-specs/openapi.yaml --output apps/web/src/api/types.ts'"
```

---

## 14. CI/CD & Deployment Pipeline

### 14.1 Git Workflow

**Decision:** **Trunk-based development** with short-lived feature branches.

- `main` branch is always deployable.
- Feature branches live < 3 days.
- Feature flags (simple environment variables or lightweight config) for incomplete features.

### 14.2 CI Pipeline (GitHub Actions Example)

**On every PR:**
1. Lint (Go: `golangci-lint`, TS: `eslint` + `prettier`).
2. Unit tests (parallel by service).
3. Integration tests (spin up PostgreSQL in Docker).
4. Contract tests (validate OpenAPI specs against implementations).
5. E2E tests (spin up full stack, run Playwright).
6. Security scan (`trivy` for dependencies, `gosec` for Go).
7. Build container images (push to registry on merge).

**On merge to main:**
1. Run full test suite.
2. Build and push images with semantic version + Git SHA tags.
3. Deploy to staging environment automatically.
4. Run smoke tests on staging.
5. Send Slack notification with deployment status.

### 14.3 Deployment Strategy

**MVP:** Simple rolling deployment on a single EKS cluster or even EC2/ECS to reduce Kubernetes complexity.

**Why:** The PRD recommends EKS, but for MVP 1.0 with a small team, ECS Fargate or even EC2 with Docker Compose can get you to market faster. Migrate to EKS when you need multi-service orchestration, auto-scaling, or complex networking.

**Database:** Use AWS RDS PostgreSQL (Multi-AZ for production).

**Evidence:** Use AWS S3 with Object Lock enabled.

---

## 15. Observability & Operations

### 15.1 Structured Logging

**Decision:** Use **JSON structured logging** everywhere.

**Required fields in every log line:**
```json
{
  "timestamp": "2025-01-15T10:30:00Z",
  "level": "info",
  "message": "Control created",
  "service": "control-service",
  "version": "1.2.3",
  "traceId": "abc123",
  "spanId": "def456",
  "tenantId": "tenant-uuid",
  "userId": "user-ulid",
  "requestId": "req-uuid",
  "durationMs": 45,
  "path": "/controls",
  "method": "POST",
  "statusCode": 201
}
```

**Tools:** Go: `uber-go/zap`. Node.js: `pino`.

### 15.2 Distributed Tracing

**Decision:** Use **OpenTelemetry** with Jaeger (local) / AWS X-Ray or Grafana Tempo (prod).

**Trace every:**
- Incoming HTTP request
- Database query
- External API call (S3, etc.)
- Background job execution

**Why:** Essential for debugging cross-module issues (e.g., "Why did the dashboard not update after the control failed?").

### 15.3 Metrics

**Decision:** Use **Prometheus** metrics endpoint (`/metrics`) on every service.

**Key metrics:**
- `http_requests_total` (by path, method, status)
- `http_request_duration_seconds` (histogram)
- `db_query_duration_seconds`
- `events_published_total`
- `events_consumed_total`
- `bulk_import_rows_processed_total`
- `authorization_decisions_total` (by result: allow/deny)

**Dashboards:** Grafana with pre-built dashboards for:
- API health and latency
- Database performance
- Event processing lag
- Error rates by service

### 15.4 Health Checks

Every service exposes:
- `GET /health/live` — Service is running (Kubernetes liveness probe).
- `GET /health/ready` — Service can accept traffic (DB connected, dependencies healthy) — Kubernetes readiness probe.
- `GET /health/deep` — Optional deep check (S3 connectivity, etc.).

### 15.5 Alerting Rules

Define from day 1:
- Error rate > 1% for 5 minutes → Page on-call.
- API p95 latency > 3 seconds → Alert.
- Database connection pool saturation > 80% → Alert.
- Event processing lag > 5 minutes → Alert.
- Unauthorized access spike (> 10 denials/minute from same IP) → Security alert.

---

## 16. Development Accelerators

### 16.1 Code Generation

Set up code generation for:
1. **API types:** OpenAPI → TypeScript (frontend) + Go structs (backend).
2. **Database models:** SQL schema → Go structs + repository interfaces (using `sqlc` or `jet`).
3. **Event types:** Event definition YAML → TypeScript + Go constants + validator functions.
4. **GraphQL (future):** Schema → resolvers + types.

**Tool recommendations:**
- `sqlc` (Go): Generates type-safe Go code from SQL queries. Far better than ORM for complex queries.
- `openapi-typescript` + `oapi-codegen`: Type-safe API clients and server stubs.
- `protoc` or custom CLI: Event type generation.

### 16.2 Feature Flags

Use simple **environment-based feature flags** for MVP:

```typescript
const features = {
  advancedAnalytics: process.env.ENABLE_ADVANCED_ANALYTICS === 'true',
  graphVisualization: process.env.ENABLE_GRAPH_VIZ === 'true',
  bulkImport: true, // Always on in MVP
};
```

**Benefits:** Merge incomplete features to main without exposing them. Enable beta features for specific tenants.

### 16.3 Shared Libraries

Publish internal packages for:
- `@grc-platform/api-client` — Auto-generated API types and fetch wrappers.
- `@grc-platform/auth` — Permission hooks, JWT handling, tenant context.
- `@grc-platform/ui` — Design system components (Storybook).
- `@grc-platform/events` — Event type definitions and validation.
- `@grc-platform/testing` — Test fixtures, seed data helpers, mock factories.

### 16.4 Documentation Automation

- **API docs:** Auto-generated from OpenAPI specs (Redoc or Swagger UI).
- **Architecture docs:** Maintain a `docs/` folder in the repo with Markdown. Use `mkdocs` or `Docusaurus` to publish.
- **ADR docs:** Keep ADRs in `docs/adr/` and render them in the documentation site.
- **Runbooks:** Every alert must link to a runbook in `docs/runbooks/`.

---

## 17. Killer Demo Fast-Track

### 17.1 Pre-Baked Demo Dataset

Create a `demo/` folder with a script that populates the killer demo scenario in under 30 seconds:

```bash
make demo-reset  # Clears DB and loads complete Vendor Payment Management scenario
```

**Dataset includes:**
- 1 Process: Vendor Payment Management
- 1 Risk: Duplicate or fraudulent vendor payments (with scores)
- 4 Controls: Vendor master change approval, Duplicate invoice detection, Segregation of duties review, Payment approval threshold
- 4 Obligations: Anti-fraud policy, Internal financial control, Procurement policy, Regulatory reporting
- 1 RCSA with responses (duplicate invoice detection = partially effective)
- 1 Audit engagement: Vendor Payment Controls Review
- 1 Failed test procedure
- 1 Finding, 1 Issue, 1 Action Plan
- Evidence linked to controls and tests
- Users for each persona (CRO, Compliance Officer, Auditor, Control Owner, Executive)

### 17.2 Demo Mode UI

Add a subtle "Demo Mode" banner when running locally or in a demo environment. Include:
- Quick-switch user personas (log in as CRO, then Auditor, then Executive without passwords).
- Highlight new objects created during the demo (pulse animation).
- Pre-loaded dashboard with realistic data.

### 17.3 Demo Script Documentation

Write `docs/demo-script.md` with:
- Step-by-step narrative for the Vendor Payment Management flow.
- Expected dashboard states after each step.
- Talking points for each persona view.
- Known limitations ("This will be automated in the next release").

---

## 18. Risk Mitigation for Development

| Risk | Mitigation (from this document) |
|------|--------------------------------|
| **Overbuilding the platform kernel** | Start with PostgreSQL-only. Extract graph/event stores only when metrics prove necessity. |
| **Creating three siloed modules** | Contract-first OpenAPI, shared UI components, cross-module integration tests in CI. |
| **Authorization complexity** | Start with embeddable Casbin/Oso. Policies stored in DB. Extract to SpiceDB/OPA later. |
| **Graph implementation complexity** | Use PostgreSQL recursive CTEs + unified `relationships` table. Add Neo4j only when traversal queries exceed 10 seconds consistently. |
| **Weak evidence model** | Content-addressable S3 storage, presigned URLs, checksums, version history in DB, download logging. |
| **Poor business owner adoption** | Task inbox, workflow status banners, evidence side panel, simple assessment forms. Test with non-technical users in week 6. |
| **Heavy implementation burden** | One-command local stack, pre-baked seed data, generated API clients, shared component library. |
| **Analytics deferred too late** | Event table + API foundation built in week 1-2. Projections can be added later without model changes. |
| **Slow time-to-demo** | Vertical slicing, pre-baked demo data, demo mode UI, demo script. Target week 6 for first internal demo, week 12 for external demo. |
| **Team bottlenecks** | Monorepo with clear package boundaries enables parallel work. Frontend can develop against mock APIs from week 1. |
| **Database migration chaos** | Single migration tool, migration tests in CI, `make migrate` and `make seed` commands. |
| **Production instability** | Health checks, structured logging, metrics, alerting defined before launch. Load test before release. |

---

## 19. Immediate Next Steps

1. **Review and approve this document** with the engineering lead and product owner.
2. **Write the 5 ADRs** (Section 3.2) and commit to `docs/adr/`.
3. **Set up the monorepo** with the structure defined in Section 11.1 and 13.
4. **Write OpenAPI specs** for Tenant, User, Role, Control, Risk, and Obligation (Week 1).
5. **Create the local Docker Compose stack** (Week 1).
6. **Implement the database schema** for Phase 0A (tenant, user, role, taxonomy, object registry) with migrations and RLS (Week 1-2).
7. **Generate API clients** and build the first frontend page (control list) against mock data (Week 2).
8. **Write the first cross-module integration test** skeleton (Week 2).
9. **Build the seed data script** for the killer demo (Week 2).
10. **Schedule a week 6 internal demo** to validate vertical slicing approach.

---

## Appendix A: Technology Decision Summary

| Decision | Choice | Migration Path |
|----------|--------|----------------|
| Primary language (core) | Go | N/A |
| Primary language (BFF/gateway) | Node.js/TypeScript | Can migrate BFF to Go if needed |
| Database | PostgreSQL 15+ | Shard or read replicas for scale |
| Graph store | PostgreSQL (recursive CTEs) | Neo4j or Neptune when needed |
| Event store | PostgreSQL append-only table | EventStoreDB or Kafka when needed |
| Event distribution | In-process + async workers | Kafka when multi-service |
| Authorization | Casbin or Oso | SpiceDB or OPA when scale demands |
| Search | PostgreSQL tsvector | OpenSearch when query time > 2s |
| Evidence storage | MinIO (local) / S3 (prod) | N/A |
| Frontend framework | React + TypeScript + Vite | N/A |
| Server state | TanStack Query | N/A |
| Client state | Zustand | N/A |
| CSS framework | Tailwind CSS | N/A |
| API specification | OpenAPI 3.1 | N/A |
| API style | REST | Add GraphQL BFF later if needed |
| Real-time | Server-Sent Events | WebSockets if bidirectional needed |
| Testing (E2E) | Playwright | N/A |
| Testing (API) | Schemathesis / contract tests | N/A |
| Load testing | k6 | N/A |
| CI/CD | GitHub Actions | Can migrate to any CI |
| Containers | Docker / Docker Compose | Kubernetes when needed |
| Production hosting | AWS (ECS or EKS) | Azure AKS if required |
| Logging | JSON structured (zap / pino) | N/A |
| Tracing | OpenTelemetry | N/A |
| Metrics | Prometheus | N/A |
| Dashboards | Grafana | N/A |

---

*This document is a living artifact. Update it as architecture decisions evolve during implementation.*
