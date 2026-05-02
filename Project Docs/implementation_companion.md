# Unified GRC Platform — Implementation Companion

**Version:** 1.0  
**Status:** Draft  
**Purpose:** Capture the concrete technical decisions, tool names, code patterns, SQL schemas, CLI commands, and operational specifics that complement the high-level PRD. This document is intended for engineering leads and developers who need actionable implementation guidance.

> **Note:** This is a companion to the PRD, not a replacement. The PRD remains the product source of truth. This document exists because the PRD intentionally omits tooling specifics and low-level patterns to remain stable across implementation iterations.

---

## Table of Contents

1. [Technology Decision Summary](#1-technology-decision-summary)
2. [Repository & Monorepo Structure](#2-repository--monorepo-structure)
3. [Database Schema Patterns](#3-database-schema-patterns)
4. [CLI Commands & Makefile](#4-cli-commands--makefile)
5. [Code Generation Stack](#5-code-generation-stack)
6. [Authorization Implementation Patterns](#6-authorization-implementation-patterns)
7. [Event Store & Outbox Implementation](#7-event-store--outbox-implementation)
8. [Evidence Storage Implementation](#8-evidence-storage-implementation)
9. [Search Implementation](#9-search-implementation)
10. [Frontend Patterns](#10-frontend-patterns)
11. [Testing Stack & Patterns](#11-testing-stack--patterns)
12. [CI/CD Pipeline](#12-cicd-pipeline)
13. [Observability Implementation](#13-observability-implementation)
14. [Feature Flags](#14-feature-flags)
15. [Local Development Setup](#15-local-development-setup)

---

## 1. Technology Decision Summary

| Decision | Chosen Tool / Approach | Migration Path | Rationale |
|----------|------------------------|----------------|-----------|
| Container Platform (local) | Docker Compose | AWS ECS/Fargate or EKS for production | One-command local stack, minimal ops overhead |
| Container Platform (prod) | AWS ECS/Fargate (MVP) → AWS EKS (later) | Azure AKS if required by strategic customers | EKS is powerful but adds operational complexity; defer until multi-service scaling is needed |
| Transactional DB | PostgreSQL 15+ | Read replicas, partitioning, sharding | Single operational truth, RLS support, JSONB for custom fields |
| Graph Store (MVP) | PostgreSQL recursive CTEs + unified `relationships` table | Neo4j or Amazon Neptune when traversal queries consistently exceed 10 seconds | Avoid operationalizing a second database for MVP |
| Event Store (MVP) | PostgreSQL append-only `events` table | EventStoreDB or Kafka when real-time streaming and external integrations require it | Simpler operations, satisfies MVP audit requirements |
| Event Distribution (MVP) | In-process handlers + async worker polling | Kafka-compatible bus when multi-service or high-throughput | Reduces infrastructure footprint |
| Authorization (MVP) | Casbin or Oso (embedded) | SpiceDB or OPA when policy scale demands independent service | Faster to embed; supports RBAC + ABAC |
| Search (MVP) | PostgreSQL `tsvector` + GIN index | OpenSearch/Elasticsearch when query time exceeds 2 seconds consistently | Good enough for MVP; easy to extract later |
| Evidence Storage (local) | MinIO (S3-compatible) | AWS S3 with Object Lock / WORM for production | Zero code changes when moving to S3 |
| Core Services Language | Go 1.22+ | N/A | Performance, concurrency, type safety, cloud-native |
| API Gateway / BFF | Node.js 20+ with TypeScript | Can migrate BFF to Go if needed | Rapid API orchestration, frontend-aligned |
| API Specification | OpenAPI 3.1 | N/A | Contract-first, generates clients and server stubs |
| API Style | REST (MVP) | Add GraphQL BFF later if relationship-heavy queries demand it | Enterprise-friendly, stable, cacheable |
| Real-Time Updates | Server-Sent Events (SSE) | WebSockets if bidirectional communication is needed | Simpler than WebSockets, works through proxies |
| Frontend Framework | React 18 + TypeScript 5 | N/A | Standard, well-supported, large talent pool |
| Frontend Build Tool | Vite 5 | N/A | Fast HMR, modern DX |
| Server State | TanStack Query (React Query) v5 | N/A | Caching, background refetching, optimistic updates |
| Client State | Zustand | N/A | Minimal, effective, no boilerplate |
| CSS Framework | Tailwind CSS 3 | N/A | Utility-first, consistent design system |
| Database Migrations | `golang-migrate` (preferred) or `node-pg-migrate` | N/A | One tool for consistency across Go/Node |
| Go Hot Reload | `cosmtrek/air` | N/A | Standard for Go development |
| Node.js Dev Runner | `tsx` (TypeScript execution) | N/A | Fast, no separate compile step |
| API Client Generation | `openapi-typescript` (frontend) + `oapi-codegen` (Go backend) | N/A | Type-safe clients from OpenAPI specs |
| Contract Testing | `schemathesis` or `dredd` | N/A | Auto-generated tests from OpenAPI |
| E2E Testing | Playwright | N/A | Modern, reliable, cross-browser |
| Load Testing | k6 | N/A | Developer-friendly, CI-integrated |
| Go Logging | `uber-go/zap` | N/A | High-performance structured JSON logging |
| Node.js Logging | `pino` | N/A | Fast structured JSON logging |
| Distributed Tracing | OpenTelemetry → Jaeger (local) / AWS X-Ray or Grafana Tempo (prod) | N/A | Vendor-neutral, widely supported |
| Metrics | Prometheus + Grafana | N/A | Industry standard |
| CI/CD Platform | GitHub Actions | Can migrate to any CI | Native GitHub integration, free for public repos |
| Documentation Site | `mkdocs` or Docusaurus | N/A | Auto-published from `docs/` folder |
| Feature Flags | Environment variables (MVP) | LaunchDarkly or Unleash when complexity demands | Simplest possible approach |

---

## 2. Repository & Monorepo Structure

```
unified-grc-platform/
├── .github/
│   └── workflows/
│       ├── ci.yml              # PR checks
│       └── deploy-staging.yml  # Merge to main
├── adr/                        # Architecture Decision Records
│   ├── adr-001-postgresql-first-mvp.md
│   ├── adr-002-backend-boundaries.md
│   ├── adr-003-embedded-authz.md
│   ├── adr-004-monorepo-structure.md
│   ├── adr-005-event-outbox.md
│   ├── adr-006-openapi-rest.md
│   ├── adr-007-evidence-storage.md
│   ├── adr-008-tenancy-rls.md
│   └── adr-009-deployment-path.md
├── api-specs/                  # OpenAPI 3.1 source of truth
│   ├── common/
│   │   ├── schemas.yaml        # ULID, TenantID, AuditMetadata, Error, Pagination
│   │   └── parameters.yaml     # Filtering, tenant headers
│   ├── tenant/
│   ├── user/
│   ├── role/
│   ├── control/
│   ├── risk/
│   ├── obligation/
│   ├── audit/
│   ├── issue/
│   ├── evidence/
│   ├── workflow/
│   ├── event/
│   ├── search/
│   └── import/
├── apps/
│   ├── web/                    # React frontend application
│   │   ├── src/
│   │   │   ├── modules/
│   │   │   │   ├── risk/
│   │   │   │   ├── control/
│   │   │   │   ├── compliance/
│   │   │   │   ├── audit/
│   │   │   │   └── shared/     # Cross-module components
│   │   │   ├── components/     # Global components (layout, nav)
│   │   │   ├── hooks/          # Global hooks (useTenant, usePermissions, useSearch)
│   │   │   ├── lib/            # Utils, API client init
│   │   │   └── api/
│   │   │       └── types.ts    # Generated from OpenAPI
│   │   ├── package.json
│   │   └── vite.config.ts
│   └── api-gateway/            # Node.js/TypeScript BFF
│       ├── src/
│       ├── package.json
│       └── tsconfig.json
├── packages/
│   ├── ui/                     # Shared React component library (Storybook)
│   │   ├── src/
│   │   │   ├── components/
│   │   │   │   ├── ObjectDetailShell.tsx
│   │   │   │   ├── RelationshipPanel.tsx
│   │   │   │   ├── Timeline.tsx
│   │   │   │   ├── EvidencePanel.tsx
│   │   │   │   ├── WorkflowBanner.tsx
│   │   │   │   ├── TaskInbox.tsx
│   │   │   │   ├── ImpactAnalysis.tsx
│   │   │   │   └── PermissionGuard.tsx
│   │   │   └── index.ts
│   │   ├── package.json
│   │   └── .storybook/
│   ├── api-client/             # Generated API client
│   ├── auth/                   # Auth context, permission hooks, route guards
│   ├── state/                  # Zustand stores and TanStack Query config
│   └── testing/                # Test fixtures, mock factories, seed helpers
├── services/
│   ├── control-service/        # Go service
│   │   ├── cmd/
│   │   ├── internal/
│   │   │   ├── domain/
│   │   │   ├── repository/
│   │   │   ├── service/
│   │   │   ├── handler/
│   │   │   └── event/
│   │   ├── migrations/
│   │   ├── go.mod
│   │   └── Dockerfile
│   ├── risk-service/           # Go service
│   ├── audit-service/          # Go service
│   ├── compliance-service/     # Go service
│   ├── workflow-service/       # Go service
│   └── evidence-service/       # Go service
├── db/
│   ├── migrations/             # Central migration folder (or per-service)
│   └── seeds/
│       ├── demo-tenant.sql
│       ├── demo-users.sql
│       └── demo-vendor-payment.sql
├── scripts/
│   ├── generate-api-client.sh
│   ├── generate-go-types.sh
│   ├── watch-api-specs.sh
│   └── seed.sh
├── docs/
│   ├── architecture/
│   ├── runbooks/
│   ├── demo-script.md
│   └── api/
├── docker-compose.yml
├── Makefile
├── go.work                     # Go workspace for multi-module
└── pnpm-workspace.yaml         # pnpm workspace for Node packages
```

---

## 3. Database Schema Patterns

### 3.1 ULID Storage

```sql
-- Create ULID type if not using application-level generation
-- Store as CHAR(26) for readability or BYTEA(16) for compactness
-- Recommended: CHAR(26) for debugging and support

CREATE DOMAIN ulid AS CHAR(26)
  CHECK (VALUE ~ '^[0-9A-Z]{26}$');
```

**Application libraries:**
- Go: `github.com/oklog/ulid/v2`
- Node.js: `ulid` npm package

### 3.2 Base Table Pattern

Every tenant-owned table should follow this pattern:

```sql
CREATE TABLE controls (
  id ulid PRIMARY KEY,
  tenant_id UUID NOT NULL REFERENCES tenants(id),
  
  -- Business fields
  title TEXT NOT NULL,
  description TEXT,
  status TEXT NOT NULL DEFAULT 'DRAFT',
  effectiveness_rating TEXT,
  
  -- Temporal / audit
  valid_from TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  valid_to TIMESTAMPTZ,
  deleted_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  created_by ulid NOT NULL,
  updated_by ulid NOT NULL,
  version INTEGER NOT NULL DEFAULT 1,
  
  -- Custom fields
  custom_fields JSONB DEFAULT '{}',
  
  -- Search
  search_vector TSVECTOR
);

-- Tenant isolation
ALTER TABLE controls ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON controls
  FOR ALL
  USING (tenant_id = current_setting('app.current_tenant')::UUID);

-- Indexes
CREATE INDEX idx_controls_tenant_status ON controls(tenant_id, status)
  WHERE deleted_at IS NULL;
CREATE INDEX idx_controls_search ON controls USING GIN(search_vector);
CREATE INDEX idx_controls_custom ON controls USING GIN(custom_fields);
```

### 3.3 Unified Relationships Table

```sql
CREATE TABLE relationships (
  id ulid PRIMARY KEY,
  tenant_id UUID NOT NULL REFERENCES tenants(id),
  
  source_id ulid NOT NULL,
  source_type TEXT NOT NULL,
  target_id ulid NOT NULL,
  target_type TEXT NOT NULL,
  relationship_type TEXT NOT NULL,
  
  status TEXT NOT NULL DEFAULT 'ACTIVE',
  metadata JSONB DEFAULT '{}',
  
  approved_by ulid,
  approved_at TIMESTAMPTZ,
  effective_from TIMESTAMPTZ DEFAULT NOW(),
  effective_to TIMESTAMPTZ,
  evidence_refs JSONB DEFAULT '[]',
  
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  created_by ulid NOT NULL,
  version INTEGER NOT NULL DEFAULT 1,
  
  -- Prevent duplicate active relationships
  CONSTRAINT unique_active_relationship 
    UNIQUE NULLS NOT DISTINCT (tenant_id, source_id, source_type, target_id, target_type, relationship_type, status)
    WHERE status = 'ACTIVE' AND deleted_at IS NULL
);

-- Graph traversal indexes
CREATE INDEX idx_rel_source ON relationships(tenant_id, source_id, source_type, status)
  WHERE deleted_at IS NULL;
CREATE INDEX idx_rel_target ON relationships(tenant_id, target_id, target_type, status)
  WHERE deleted_at IS NULL;
CREATE INDEX idx_rel_type ON relationships(tenant_id, relationship_type, status)
  WHERE deleted_at IS NULL;
CREATE INDEX idx_rel_effective ON relationships(tenant_id, effective_from, effective_to)
  WHERE deleted_at IS NULL;

ALTER TABLE relationships ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON relationships
  FOR ALL
  USING (tenant_id = current_setting('app.current_tenant')::UUID);
```

### 3.4 Event / Outbox Table

```sql
CREATE TABLE events (
  id ulid PRIMARY KEY,
  tenant_id UUID NOT NULL,
  
  event_type TEXT NOT NULL,
  aggregate_id ulid NOT NULL,
  aggregate_type TEXT NOT NULL,
  
  actor_id ulid NOT NULL,
  actor_role TEXT,
  timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  source_ip INET,
  
  correlation_id UUID NOT NULL,
  causation_id ulid,
  
  before_hash TEXT,
  after_hash TEXT,
  payload JSONB NOT NULL,
  
  policy_decision_id ulid,
  workflow_instance_id ulid,
  signature TEXT,
  
  -- Outbox fields
  published BOOLEAN NOT NULL DEFAULT FALSE,
  published_at TIMESTAMPTZ,
  publish_attempts INTEGER NOT NULL DEFAULT 0,
  last_error TEXT
);

-- Query indexes
CREATE INDEX idx_events_aggregate ON events(tenant_id, aggregate_type, aggregate_id, timestamp DESC);
CREATE INDEX idx_events_type ON events(tenant_id, event_type, timestamp DESC);
CREATE INDEX idx_events_correlation ON events(correlation_id);
CREATE INDEX idx_events_unpublished ON events(published, publish_attempts)
  WHERE published = FALSE AND publish_attempts < 5;

-- Note: events table may skip RLS if events are queried by admin/audit roles only,
-- or enforce RLS if tenant-scoped event APIs are exposed.
```

### 3.5 Evidence Table

```sql
CREATE TABLE evidence (
  id ulid PRIMARY KEY,
  tenant_id UUID NOT NULL,
  
  title TEXT NOT NULL,
  description TEXT,
  
  file_name TEXT NOT NULL,
  file_size BIGINT NOT NULL,
  mime_type TEXT NOT NULL,
  storage_key TEXT NOT NULL,
  storage_bucket TEXT NOT NULL,
  checksum TEXT NOT NULL,  -- SHA-256
  
  uploaded_by ulid NOT NULL,
  uploaded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  
  version INTEGER NOT NULL DEFAULT 1,
  version_history JSONB DEFAULT '[]',
  
  sensitivity TEXT NOT NULL DEFAULT 'INTERNAL',
  retention_tag TEXT,
  legal_hold BOOLEAN DEFAULT FALSE,
  approval_status TEXT DEFAULT 'PENDING',
  expires_at TIMESTAMPTZ,
  
  related_objects JSONB DEFAULT '[]',
  
  search_vector TSVECTOR,
  
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  created_by ulid NOT NULL,
  updated_by ulid NOT NULL,
  deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_evidence_tenant ON evidence(tenant_id, deleted_at)
  WHERE deleted_at IS NULL;
CREATE INDEX idx_evidence_search ON evidence USING GIN(search_vector);
CREATE INDEX idx_evidence_related ON evidence USING GIN(related_objects);

ALTER TABLE evidence ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON evidence
  FOR ALL
  USING (tenant_id = current_setting('app.current_tenant')::UUID);
```

### 3.6 Search Vector Update Trigger

```sql
CREATE OR REPLACE FUNCTION update_search_vector()
RETURNS TRIGGER AS $$
BEGIN
  NEW.search_vector :=
    setweight(to_tsvector('english', COALESCE(NEW.title, '')), 'A') ||
    setweight(to_tsvector('english', COALESCE(NEW.description, '')), 'B');
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER controls_search_update
  BEFORE INSERT OR UPDATE ON controls
  FOR EACH ROW
  EXECUTE FUNCTION update_search_vector();
```

### 3.7 Field Definitions Registry

```sql
CREATE TABLE field_definitions (
  id ulid PRIMARY KEY,
  tenant_id UUID NOT NULL,
  entity_type TEXT NOT NULL,      -- 'Control', 'Risk', etc.
  field_name TEXT NOT NULL,
  field_type TEXT NOT NULL,       -- 'TEXT', 'NUMBER', 'DATE', 'SELECT', 'MULTI_SELECT', 'BOOLEAN'
  options JSONB,                  -- For SELECT types: ["Option A", "Option B"]
  required BOOLEAN DEFAULT FALSE,
  default_value JSONB,
  validation_rules JSONB,         -- { min: 0, max: 100, pattern: "..." }
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  
  CONSTRAINT unique_field_per_entity 
    UNIQUE (tenant_id, entity_type, field_name)
);
```

---

## 4. CLI Commands & Makefile

```makefile
.PHONY: help up down migrate migrate-down seed demo-reset test test-e2e lint build generate-api dev

help:
	@echo "Unified GRC Platform — Development Commands"
	@echo "  make up           Start local stack (docker compose up --build)"
	@echo "  make down         Stop local stack"
	@echo "  make migrate      Run database migrations"
	@echo "  make migrate-down Rollback last migration"
	@echo "  make seed         Seed development data"
	@echo "  make demo-reset   Reset DB and load full Vendor Payment demo"
	@echo "  make test         Run unit and integration tests"
	@echo "  make test-e2e     Run Playwright E2E tests"
	@echo "  make lint         Run linters (golangci-lint, eslint, prettier)"
	@echo "  make build        Build all services and frontend"
	@echo "  make generate-api Regenerate API clients from OpenAPI specs"
	@echo "  make dev          Start all services in hot-reload mode"

up:
	docker compose up --build

down:
	docker compose down -v

migrate:
	migrate -path db/migrations -database "postgres://grc:grc@localhost:5432/grc?sslmode=disable" up

migrate-down:
	migrate -path db/migrations -database "postgres://grc:grc@localhost:5432/grc?sslmode=disable" down 1

seed:
	psql postgres://grc:grc@localhost:5432/grc -f db/seeds/demo-tenant.sql
	psql postgres://grc:grc@localhost:5432/grc -f db/seeds/demo-users.sql

demo-reset:
	@echo "Resetting database and loading Vendor Payment Management demo..."
	docker compose down -v
	docker compose up -d postgres minio
	@sleep 3
	make migrate
	psql postgres://grc:grc@localhost:5432/grc -f db/seeds/demo-tenant.sql
	psql postgres://grc:grc@localhost:5432/grc -f db/seeds/demo-users.sql
	psql postgres://grc:grc@localhost:5432/grc -f db/seeds/demo-vendor-payment.sql
	@echo "Demo ready at http://localhost:3000"

test:
	go test ./services/...
	cd apps/web && npm run test

test-e2e:
	cd e2e && npx playwright test

lint:
	golangci-lint run ./services/...
	cd apps/web && npm run lint
	cd apps/web && npm run format:check

build:
	cd apps/web && npm run build
	docker compose build

generate-api:
	@echo "Generating TypeScript API types..."
	openapi-typescript api-specs/openapi.yaml --output packages/api-client/src/types.ts
	@echo "Generating Go server stubs..."
	oapi-codegen --config api-specs/oapi-config.yaml api-specs/openapi.yaml
	@echo "Generating contract test fixtures..."
	schemathesis prepare api-specs/openapi.yaml

dev:
	@echo "Starting all services in development mode..."
	docker compose up -d postgres minio redis mailpit
	make migrate
	make seed
	concurrently \
	  "air -c services/control-service/.air.toml" \
	  "air -c services/risk-service/.air.toml" \
	  "tsx watch apps/api-gateway/src/index.ts" \
	  "cd apps/web && npm run dev"
```

---

## 5. Code Generation Stack

### 5.1 OpenAPI Type Generation

**Frontend (TypeScript):**
```bash
npx openapi-typescript api-specs/openapi.yaml \
  --output packages/api-client/src/types.ts
```

**Go backend:**
```bash
go install github.com/deepmap/oapi-codegen/cmd/oapi-codegen@latest

oapi-codegen \
  --generate types,server,spec \
  --package api \
  api-specs/control-api.yaml \
  > services/control-service/internal/api/control_api.gen.go
```

### 5.2 Database Code Generation (Go)

**Tool:** `sqlc`

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

**Configuration (`sqlc.yaml`):**
```yaml
version: "2"
sql:
  - schema: "db/migrations"
    queries: "services/control-service/internal/repository/queries"
    engine: "postgresql"
    gen:
      go:
        package: "repository"
        out: "services/control-service/internal/repository"
        sql_package: "pgx/v5"
        emit_json_tags: true
        emit_pointers_for_null_types: true
        overrides:
          - db_type: "uuid"
            go_type: "github.com/google/uuid.UUID"
          - db_type: "ulid"
            go_type: "string"
```

**Example query file (`queries/controls.sql`):**
```sql
-- name: GetControl :one
SELECT * FROM controls
WHERE id = $1 AND tenant_id = $2 AND deleted_at IS NULL;

-- name: ListControls :many
SELECT * FROM controls
WHERE tenant_id = $1 AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CreateControl :one
INSERT INTO controls (id, tenant_id, title, description, status, created_by, updated_by)
VALUES ($1, $2, $3, $4, $5, $6, $6)
RETURNING *;
```

**Generate:**
```bash
sqlc generate -f sqlc.yaml
```

### 5.3 Watch Mode for API Specs

```bash
# scripts/watch-api-specs.sh
#!/bin/bash
npx chokidar-cli "api-specs/**/*.yaml" -c \
  "openapi-typescript api-specs/openapi.yaml --output packages/api-client/src/types.ts"
```

**package.json script:**
```json
{
  "scripts": {
    "watch:api": "chokidar 'api-specs/**/*.yaml' -c 'npm run generate-api'",
    "generate-api": "openapi-typescript api-specs/openapi.yaml --output packages/api-client/src/types.ts"
  }
}
```

---

## 6. Authorization Implementation Patterns

### 6.1 Casbin Model File

**File:** `services/control-service/auth/model.conf`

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
m = g(r.sub, p.sub, r.dom) && \
    g2(r.obj, p.obj, r.dom) && \
    r.dom == p.dom && \
    r.act == p.act || \
    r.sub == "superadmin"
```

### 6.2 Example Policy CSV

**File:** `services/control-service/auth/policy.csv`

```csv
# Role inheritance (user, role, tenant)
g, alice, role:risk_manager, tenant:acme
g, bob, role:auditor, tenant:acme
g, carol, role:control_owner, tenant:acme

# Coarse permissions
p, role:risk_manager, tenant:acme, risk:*, *, allow
p, role:risk_manager, tenant:acme, control:*, read, allow
p, role:risk_manager, tenant:acme, control:*, edit, allow
p, role:auditor, tenant:acme, audit_engagement:assigned, read, allow
p, role:auditor, tenant:acme, audit_engagement:assigned, edit, allow
p, role:auditor, tenant:acme, finding:*, read, allow
p, role:control_owner, tenant:acme, control:owned, read, allow
p, role:control_owner, tenant:acme, control:owned, edit, allow
p, role:control_owner, tenant:acme, evidence:*, read, allow
p, role:control_owner, tenant:acme, evidence:*, create, allow

# ABAC: Deny cross-region access
p, role:auditor, tenant:acme, finding:region_b, read, deny
```

### 6.3 Authorization Middleware (Go Pseudo-Pattern)

```go
// middleware/authz.go
func AuthorizationMiddleware(enforcer *casbin.Enforcer) func(http.Handler) http.Handler {
  return func(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      ctx := r.Context()
      
      // 1. Extract user from context (set by auth middleware)
      user := auth.UserFromContext(ctx)
      
      // 2. Extract tenant
      tenantID := r.Header.Get("X-Tenant-ID")
      
      // 3. Load resource attributes
      resourceID := chi.URLParam(r, "id")
      resourceType := resolveResourceType(r.URL.Path)
      
      // 4. Enrich with dynamic attributes (ownership, region, etc.)
      attrs := loadResourceAttributes(ctx, resourceType, resourceID)
      
      // 5. Policy check
      allowed, err := enforcer.Enforce(user.Role, tenantID, attrs.String(), r.Method)
      if err != nil || !allowed {
        // 6. Log denial
        logAuthzDenial(ctx, user, resourceType, resourceID, r.Method)
        http.Error(w, "Forbidden", http.StatusForbidden)
        return
      }
      
      next.ServeHTTP(w, r)
    })
  }
}
```

### 6.4 Permission-Aware Query Modifier

```go
// repository/query_modifier.go
func WithPermissionFilter(query sq.SelectBuilder, user auth.User) sq.SelectBuilder {
  // Base tenant filter
  query = query.Where(sq.Eq{"tenant_id": user.TenantID})
  
  // Role-based filters
  switch user.Role {
  case "auditor":
    // Limit to assigned engagements
    assignedIDs := getAssignedEngagementIDs(user.ID)
    query = query.Where(sq.Or{
      sq.Eq{"id": assignedIDs},
      sq.Eq{"created_by": user.ID},
    })
  case "control_owner":
    query = query.Where(sq.Or{
      sq.Eq{"owner_id": user.ID},
      sq.Eq{"created_by": user.ID},
    })
  }
  
  // Exclude archived unless explicitly requested
  query = query.Where(sq.Eq{"deleted_at": nil})
  
  return query
}
```

### 6.5 Frontend `usePermission` Hook

```typescript
// packages/auth/src/usePermission.ts
import { useCallback } from 'react';
import { useAuthStore } from './authStore';

export function usePermission() {
  const { user, permissions } = useAuthStore();
  
  const can = useCallback((action: string, resourceType: string, resourceId?: string): boolean => {
    // Check cached coarse permissions first
    const coarseKey = `${action}:${resourceType}:*`;
    if (permissions.has(coarseKey)) return true;
    
    // If resource-specific, query backend
    if (resourceId) {
      return checkPermissionAPI(action, resourceType, resourceId);
    }
    
    return false;
  }, [permissions]);
  
  const cannot = useCallback((action: string, resourceType: string, resourceId?: string): boolean => {
    return !can(action, resourceType, resourceId);
  }, [can]);
  
  return { can, cannot };
}
```

---

## 7. Event Store & Outbox Implementation

### 7.1 Transactional Outbox Pattern

```go
// repository/event_outbox.go
func (r *Repository) PublishEvent(ctx context.Context, tx pgx.Tx, event Event) error {
  // Events are inserted in the SAME transaction as business changes
  _, err := tx.Exec(ctx, `
    INSERT INTO events (id, tenant_id, event_type, aggregate_id, aggregate_type,
                        actor_id, actor_role, correlation_id, causation_id,
                        before_hash, after_hash, payload, policy_decision_id, workflow_instance_id)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
  `, event.ID, event.TenantID, event.Type, event.AggregateID, event.AggregateType,
     event.ActorID, event.ActorRole, event.CorrelationID, event.CausationID,
     event.BeforeHash, event.AfterHash, event.Payload,
     event.PolicyDecisionID, event.WorkflowInstanceID)
  return err
}
```

### 7.2 Event Relay Worker

```go
// worker/event_relay.go
func (w *EventRelay) Start(ctx context.Context) {
  ticker := time.NewTicker(5 * time.Second)
  defer ticker.Stop()
  
  for {
    select {
    case <-ticker.C:
      w.processBatch(ctx)
    case <-ctx.Done():
      return
    }
  }
}

func (w *EventRelay) processBatch(ctx context.Context) {
  // Fetch unpublished events
  events, err := w.db.Query(ctx, `
    SELECT id, tenant_id, event_type, payload 
    FROM events 
    WHERE published = FALSE AND publish_attempts < 5
    ORDER BY timestamp 
    LIMIT 100
  `)
  
  for _, event := range events {
    // Dispatch to handlers (in-process for MVP)
    handlers := w.registry.GetHandlers(event.Type)
    
    for _, handler := range handlers {
      if err := handler.Handle(ctx, event); err != nil {
        w.markFailed(ctx, event.ID, err)
        continue
      }
    }
    
    // Mark published
    w.db.Exec(ctx, `
      UPDATE events 
      SET published = TRUE, published_at = NOW(), publish_attempts = publish_attempts + 1
      WHERE id = $1
    `, event.ID)
  }
}
```

### 7.3 Idempotency for Event Handlers

```go
// handler/idempotent.go
type IdempotentHandler struct {
  db *pgxpool.Pool
}

func (h *IdempotentHandler) Handle(ctx context.Context, event Event) error {
  // Check if already processed
  var exists bool
  err := h.db.QueryRow(ctx, `
    SELECT EXISTS(SELECT 1 FROM event_handler_log 
                  WHERE event_id = $1 AND handler_name = $2)
  `, event.ID, h.Name()).Scan(&exists)
  
  if exists {
    return nil // Already processed
  }
  
  // Process
  if err := h.process(ctx, event); err != nil {
    return err
  }
  
  // Log completion
  _, err = h.db.Exec(ctx, `
    INSERT INTO event_handler_log (event_id, handler_name, processed_at)
    VALUES ($1, $2, NOW())
  `, event.ID, h.Name())
  
  return err
}
```

---

## 8. Evidence Storage Implementation

### 8.1 Presigned Upload Flow

```go
// handler/evidence.go
func (h *EvidenceHandler) RequestUpload(w http.ResponseWriter, r *http.Request) {
  ctx := r.Context()
  
  var req struct {
    Title       string `json:"title"`
    Description string `json:"description"`
    FileName    string `json:"fileName"`
    ContentType string `json:"contentType"`
    FileSize    int64  `json:"fileSize"`
  }
  
  if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
    respondError(w, err)
    return
  }
  
  // Create metadata record
  evidence := &Evidence{
    ID:          generateULID(),
    TenantID:    tenantFromContext(ctx),
    Title:       req.Title,
    FileName:    req.FileName,
    FileSize:    req.FileSize,
    MimeType:    req.ContentType,
    Status:      "PENDING_UPLOAD",
    UploadedBy:  userFromContext(ctx).ID,
  }
  
  // Generate storage key
  evidence.StorageKey = fmt.Sprintf("%s/%s/%s", evidence.TenantID, evidence.ID, req.FileName)
  evidence.StorageBucket = h.config.EvidenceBucket
  
  // Save metadata
  if err := h.repo.Create(ctx, evidence); err != nil {
    respondError(w, err)
    return
  }
  
  // Generate presigned URL (valid 15 minutes)
  presignedURL, err := h.s3.PresignedPutObject(ctx, evidence.StorageBucket, evidence.StorageKey, 15*time.Minute)
  if err != nil {
    respondError(w, err)
    return
  }
  
  respondJSON(w, http.StatusOK, map[string]any{
    "evidenceId":   evidence.ID,
    "uploadUrl":    presignedURL.String(),
    "expiresAt":    time.Now().Add(15 * time.Minute),
  })
}

func (h *EvidenceHandler) ConfirmUpload(w http.ResponseWriter, r *http.Request) {
  ctx := r.Context()
  evidenceID := chi.URLParam(r, "id")
  
  evidence, err := h.repo.Get(ctx, evidenceID)
  if err != nil {
    respondError(w, err)
    return
  }
  
  // Verify object exists in S3/MinIO
  stat, err := h.s3.StatObject(ctx, evidence.StorageBucket, evidence.StorageKey)
  if err != nil {
    respondError(w, fmt.Errorf("upload not found: %w", err))
    return
  }
  
  // Calculate checksum
  checksum := stat.Metadata.Get("X-Amz-Meta-Sha256")
  
  // Update record
  evidence.Status = "UPLOADED"
  evidence.Checksum = checksum
  evidence.UploadedAt = time.Now()
  
  if err := h.repo.Update(ctx, evidence); err != nil {
    respondError(w, err)
    return
  }
  
  // Emit event
  h.eventBus.Publish(ctx, Event{
    Type:        "EvidenceUploaded",
    AggregateID: evidence.ID,
    AggregateType: "Evidence",
    Payload: map[string]any{
      "evidenceId": evidence.ID,
      "fileName":   evidence.FileName,
      "fileSize":   evidence.FileSize,
    },
  })
  
  respondJSON(w, http.StatusOK, evidence)
}
```

### 8.2 Download with Access Logging

```go
func (h *EvidenceHandler) Download(w http.ResponseWriter, r *http.Request) {
  ctx := r.Context()
  evidenceID := chi.URLParam(r, "id")
  user := userFromContext(ctx)
  
  evidence, err := h.repo.Get(ctx, evidenceID)
  if err != nil {
    respondError(w, err)
    return
  }
  
  // Authorization check
  if !h.authz.Can(ctx, user, "download", "Evidence", evidenceID) {
    h.auditLog.Log(ctx, AuditEntry{
      Action:   "EvidenceDownloadDenied",
      ActorID:  user.ID,
      Resource: evidenceID,
      Reason:   "unauthorized",
    })
    http.Error(w, "Forbidden", http.StatusForbidden)
    return
  }
  
  // Generate presigned download URL (valid 5 minutes)
  presignedURL, err := h.s3.PresignedGetObject(ctx, evidence.StorageBucket, evidence.StorageKey, 5*time.Minute)
  if err != nil {
    respondError(w, err)
    return
  }
  
  // Log access
  h.auditLog.Log(ctx, AuditEntry{
    Action:   "EvidenceDownloaded",
    ActorID:  user.ID,
    Resource: evidenceID,
    Metadata: map[string]any{
      "fileName": evidence.FileName,
      "fileSize": evidence.FileSize,
    },
  })
  
  // Emit event
  h.eventBus.Publish(ctx, Event{
    Type:        "EvidenceDownloaded",
    AggregateID: evidence.ID,
    AggregateType: "Evidence",
    ActorID:     user.ID,
  })
  
  respondJSON(w, http.StatusOK, map[string]any{
    "downloadUrl": presignedURL.String(),
    "expiresAt":   time.Now().Add(5 * time.Minute),
  })
}
```

---

## 9. Search Implementation

### 9.1 Unified Search Query

```sql
-- Unified search across modules
WITH search_results AS (
  SELECT 
    id, tenant_id, 'Control' as type, title, description, status,
    search_vector, created_at
  FROM controls
  WHERE deleted_at IS NULL
    AND search_vector @@ plainto_tsquery('english', $1)
  
  UNION ALL
  
  SELECT 
    id, tenant_id, 'Risk' as type, title, description, status,
    search_vector, created_at
  FROM risks
  WHERE deleted_at IS NULL
    AND search_vector @@ plainto_tsquery('english', $1)
  
  UNION ALL
  
  SELECT 
    id, tenant_id, 'Finding' as type, title, description, status,
    search_vector, created_at
  FROM findings
  WHERE deleted_at IS NULL
    AND search_vector @@ plainto_tsquery('english', $1)
)
SELECT * FROM search_results
WHERE tenant_id = $2
ORDER BY ts_rank(search_vector, plainto_tsquery('english', $1)) DESC, created_at DESC
LIMIT $3 OFFSET $4;
```

### 9.2 Search Endpoint

```typescript
// apps/web/src/hooks/useSearch.ts
import { useQuery } from '@tanstack/react-query';

export function useSearch(query: string, types: string[], page = 1) {
  return useQuery({
    queryKey: ['search', query, types, page],
    queryFn: async () => {
      const response = await fetch(
        `/api/search?q=${encodeURIComponent(query)}&types=${types.join(',')}&page=${page}`
      );
      return response.json();
    },
    enabled: query.length >= 2,
  });
}
```

---

## 10. Frontend Patterns

### 10.1 Cross-Module Shared Components

```typescript
// packages/ui/src/components/RelationshipPanel.tsx
import { useQuery } from '@tanstack/react-query';

interface RelationshipPanelProps {
  objectType: string;
  objectId: string;
}

export function RelationshipPanel({ objectType, objectId }: RelationshipPanelProps) {
  const { data: relationships } = useQuery({
    queryKey: ['relationships', objectType, objectId],
    queryFn: () => fetchRelationships(objectType, objectId),
  });
  
  const grouped = groupBy(relationships?.data || [], 'relationshipType');
  
  return (
    <div className="relationship-panel">
      {Object.entries(grouped).map(([type, items]) => (
        <section key={type}>
          <h4>{formatRelationshipType(type)}</h4>
          <ul>
            {items.map(rel => (
              <li key={rel.id}>
                <Link to={`/${rel.targetType.toLowerCase()}s/${rel.targetId}`}>
                  {rel.targetTitle}
                </Link>
                <span className="status-badge">{rel.status}</span>
              </li>
            ))}
          </ul>
        </section>
      ))}
    </div>
  );
}
```

### 10.2 Permission-Aware Action Buttons

```typescript
// packages/ui/src/components/PermissionGuard.tsx
import { usePermission } from '@grc-platform/auth';

interface PermissionGuardProps {
  action: string;
  resourceType: string;
  resourceId?: string;
  children: React.ReactNode;
  fallback?: React.ReactNode;
}

export function PermissionGuard({ action, resourceType, resourceId, children, fallback }: PermissionGuardProps) {
  const { can } = usePermission();
  
  if (!can(action, resourceType, resourceId)) {
    return fallback || null;
  }
  
  return <>{children}</>;
}

// Usage:
<PermissionGuard action="edit" resourceType="Control" resourceId={control.id}>
  <button>Edit Control</button>
</PermissionGuard>
```

### 10.3 Real-Time Notifications (SSE)

```typescript
// apps/web/src/hooks/useNotifications.ts
import { useEffect, useState } from 'react';

export function useNotifications() {
  const [notifications, setNotifications] = useState<Notification[]>([]);
  
  useEffect(() => {
    const eventSource = new EventSource('/api/events/stream');
    
    eventSource.onmessage = (event) => {
      const data = JSON.parse(event.data);
      setNotifications(prev => [data, ...prev].slice(0, 50));
    };
    
    return () => eventSource.close();
  }, []);
  
  return notifications;
}
```

---

## 11. Testing Stack & Patterns

### 11.1 Cross-Module Integration Test (Go Example)

```go
// services/control-service/tests/integration/control_impact_test.go
package integration

import (
  "testing"
  "context"
  "github.com/stretchr/testify/assert"
  "github.com/stretchr/testify/require"
)

func TestControlFailureImpactsRiskAndCompliance(t *testing.T) {
  ctx := testContext(tenantID)
  
  // Setup
  risk, err := riskRepo.Create(ctx, &Risk{
    Title: "Vendor Payment Risk",
    TenantID: tenantID,
  })
  require.NoError(t, err)
  
  control, err := controlRepo.Create(ctx, &Control{
    Title: "Duplicate Invoice Detection",
    TenantID: tenantID,
    Status: "ACTIVE",
    EffectivenessRating: "Effective",
  })
  require.NoError(t, err)
  
  obligation, err := obligationRepo.Create(ctx, &Obligation{
    Title: "Anti-Fraud Policy",
    TenantID: tenantID,
  })
  require.NoError(t, err)
  
  // Link relationships
  require.NoError(t, relRepo.Link(ctx, "Risk", risk.ID, "Control", control.ID, "MITIGATED_BY"))
  require.NoError(t, relRepo.Link(ctx, "Control", control.ID, "Obligation", obligation.ID, "SATISFIES"))
  
  // Action: Mark control ineffective
  err = controlService.UpdateEffectiveness(ctx, control.ID, "Ineffective", userID)
  require.NoError(t, err)
  
  // Assert: Risk flagged
  updatedRisk, err := riskRepo.Get(ctx, risk.ID)
  require.NoError(t, err)
  assert.Equal(t, "ELEVATED", updatedRisk.ExposureStatus)
  
  // Assert: Obligation flagged
  updatedObligation, err := obligationRepo.Get(ctx, obligation.ID)
  require.NoError(t, err)
  assert.Equal(t, "GAP_IDENTIFIED", updatedObligation.ComplianceStatus)
  
  // Assert: Finding created
  findings, err := findingRepo.ListByControl(ctx, control.ID)
  require.NoError(t, err)
  assert.Len(t, findings, 1)
  
  // Assert: Issue created
  issues, err := issueRepo.ListBySource(ctx, "Control", control.ID)
  require.NoError(t, err)
  assert.Len(t, issues, 1)
  
  // Assert: Events emitted
  events, err := eventRepo.ListByAggregate(ctx, "Control", control.ID)
  require.NoError(t, err)
  assertEventExists(t, events, "ControlEffectivenessChanged")
  assertEventExists(t, events, "FindingCreated")
  assertEventExists(t, events, "IssueCreated")
}
```

### 11.2 E2E Test (Playwright Example)

```typescript
// e2e/tests/killer-demo.spec.ts
import { test, expect } from '@playwright/test';

test.describe('Vendor Payment Management Killer Demo', () => {
  test('control failure propagates across modules', async ({ page }) => {
    // Login as CRO
    await page.goto('/login');
    await page.fill('[data-testid="email"]', 'cro@demo.com');
    await page.fill('[data-testid="password"]', 'demo');
    await page.click('[data-testid="login-button"]');
    
    // Navigate to controls
    await page.click('[data-testid="nav-controls"]');
    await page.click('text=Duplicate Invoice Detection');
    
    // Verify relationships visible
    await expect(page.locator('[data-testid="relationship-panel"]')).toContainText('Vendor Payment Risk');
    await expect(page.locator('[data-testid="relationship-panel"]')).toContainText('Anti-Fraud Policy');
    
    // Change effectiveness to Ineffective
    await page.click('[data-testid="edit-effectiveness"]');
    await page.selectOption('[data-testid="effectiveness-select"]', 'Ineffective');
    await page.click('[data-testid="save"]');
    
    // Verify risk dashboard updated
    await page.click('[data-testid="nav-dashboard"]');
    await expect(page.locator('[data-testid="risk-exposure-badge"]')).toContainText('ELEVATED');
    
    // Verify finding created
    await page.click('[data-testid="nav-findings"]');
    await expect(page.locator('[data-testid="findings-list"]')).toContainText('Duplicate Invoice Detection');
    
    // Verify issue created
    await page.click('[data-testid="nav-issues"]');
    await expect(page.locator('[data-testid="issues-list"]')).toContainText('Control ineffective: Duplicate Invoice Detection');
    
    // Verify event timeline
    await page.click('[data-testid="nav-events"]');
    await expect(page.locator('[data-testid="events-list"]')).toContainText('ControlEffectivenessChanged');
    await expect(page.locator('[data-testid="events-list"]')).toContainText('FindingCreated');
  });
});
```

### 11.3 Contract Test (Schemathesis)

```bash
# CI command
schemathesis run \
  --base-url http://localhost:8080 \
  --spec api-specs/openapi.yaml \
  --checks all \
  --auth "Bearer ${TEST_TOKEN}" \
  --header "X-Tenant-ID: demo"
```

---

## 12. CI/CD Pipeline

### 12.1 GitHub Actions Workflow (`.github/workflows/ci.yml`)

```yaml
name: CI

on:
  pull_request:
    branches: [main]
  push:
    branches: [main]

jobs:
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Lint Go
        uses: golangci/golangci-lint-action@v3
        with:
          working-directory: services
      - name: Lint Frontend
        run: |
          cd apps/web && npm ci && npm run lint

  unit-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Go Unit Tests
        run: go test ./services/... -short
      - name: Frontend Unit Tests
        run: cd apps/web && npm ci && npm run test

  integration-tests:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:15
        env:
          POSTGRES_USER: grc
          POSTGRES_PASSWORD: grc
          POSTGRES_DB: grc_test
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
        ports:
          - 5432:5432
      minio:
        image: minio/minio
        env:
          MINIO_ROOT_USER: minioadmin
          MINIO_ROOT_PASSWORD: minioadmin
        ports:
          - 9000:9000
          - 9001:9001
    steps:
      - uses: actions/checkout@v4
      - name: Run Migrations
        run: |
          migrate -path db/migrations -database "postgres://grc:grc@localhost:5432/grc_test?sslmode=disable" up
      - name: Integration Tests
        run: go test ./services/... -run Integration -v

  contract-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Contract Tests
        run: |
          docker compose up -d api-gateway
          sleep 10
          schemathesis run --base-url http://localhost:8080 --spec api-specs/openapi.yaml --checks all

  e2e-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Start Full Stack
        run: |
          docker compose up -d
          make migrate
          make seed
      - name: Install Playwright
        run: |
          cd e2e && npm ci && npx playwright install
      - name: Run E2E Tests
        run: cd e2e && npx playwright test
      - name: Upload Results
        uses: actions/upload-artifact@v3
        with:
          name: playwright-report
          path: e2e/playwright-report/

  security-scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Trivy Scan
        uses: aquasecurity/trivy-action@master
        with:
          scan-type: 'fs'
          format: 'sarif'
          output: 'trivy-results.sarif'
      - name: GoSec
        uses: securego/gosec@master
        with:
          args: './services/...'

  build:
    runs-on: ubuntu-latest
    needs: [lint, unit-tests, integration-tests, contract-tests]
    if: github.ref == 'refs/heads/main'
    steps:
      - uses: actions/checkout@v4
      - name: Build Images
        run: docker compose build
      - name: Push to ECR
        run: |
          aws ecr get-login-password | docker login --username AWS --password-stdin $ECR_REGISTRY
          docker tag grc-platform:latest $ECR_REGISTRY/grc-platform:${{ github.sha }}
          docker push $ECR_REGISTRY/grc-platform:${{ github.sha }}
```

---

## 13. Observability Implementation

### 13.1 Structured Log Schema

```go
// services/control-service/internal/logger/logger.go
func (l *Logger) Info(ctx context.Context, msg string, fields ...zap.Field) {
  traceID := trace.SpanFromContext(ctx).SpanContext().TraceID().String()
  requestID, _ := ctx.Value("requestId").(string)
  tenantID, _ := ctx.Value("tenantId").(string)
  userID, _ := ctx.Value("userId").(string)
  
  l.zap.Info(msg, append(fields,
    zap.String("traceId", traceID),
    zap.String("requestId", requestID),
    zap.String("tenantId", tenantID),
    zap.String("userId", userID),
    zap.String("service", "control-service"),
    zap.String("version", l.version),
  )...)
}
```

### 13.2 Health Endpoints

```go
// handler/health.go
func (h *HealthHandler) Live(w http.ResponseWriter, r *http.Request) {
  respondJSON(w, http.StatusOK, map[string]string{"status": "alive"})
}

func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
  // Check database
  if err := h.db.Ping(r.Context()); err != nil {
    respondJSON(w, http.StatusServiceUnavailable, map[string]string{
      "status": "not_ready",
      "reason": "database_unavailable",
    })
    return
  }
  
  respondJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}
```

### 13.3 Prometheus Metrics

```go
// metrics/metrics.go
var (
  HTTPRequestsTotal = prometheus.NewCounterVec(
    prometheus.CounterOpts{
      Name: "http_requests_total",
      Help: "Total HTTP requests",
    },
    []string{"path", "method", "status"},
  )
  
  HTTPRequestDuration = prometheus.NewHistogramVec(
    prometheus.HistogramOpts{
      Name: "http_request_duration_seconds",
      Help: "HTTP request duration",
      Buckets: prometheus.DefBuckets,
    },
    []string{"path", "method"},
  )
  
  DBQueryDuration = prometheus.NewHistogramVec(
    prometheus.HistogramOpts{
      Name: "db_query_duration_seconds",
      Help: "Database query duration",
    },
    []string{"query", "table"},
  )
  
  AuthzDecisionsTotal = prometheus.NewCounterVec(
    prometheus.CounterOpts{
      Name: "authorization_decisions_total",
      Help: "Authorization decisions",
    },
    []string{"result"}, // allow, deny
  )
)
```

---

## 14. Feature Flags

**Approach for MVP:** Environment variables only.

```typescript
// packages/state/src/features.ts
export const features = {
  advancedAnalytics: import.meta.env.VITE_ENABLE_ADVANCED_ANALYTICS === 'true',
  graphVisualization: import.meta.env.VITE_ENABLE_GRAPH_VIZ === 'true',
  aiSuggestions: import.meta.env.VITE_ENABLE_AI_SUGGESTIONS === 'true',
  bulkImport: true, // Always on in MVP
};

export function isFeatureEnabled(feature: keyof typeof features): boolean {
  return features[feature] ?? false;
}
```

**Backend:**
```go
// config/features.go
type Features struct {
  AdvancedAnalytics bool `env:"ENABLE_ADVANCED_ANALYTICS" envDefault:"false"`
  GraphViz          bool `env:"ENABLE_GRAPH_VIZ" envDefault:"false"`
}
```

---

## 15. Local Development Setup

### 15.1 `docker-compose.yml`

```yaml
version: '3.8'

services:
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_USER: grc
      POSTGRES_PASSWORD: grc
      POSTGRES_DB: grc
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U grc"]
      interval: 5s
      timeout: 5s
      retries: 5

  minio:
    image: minio/minio:latest
    command: server /data --console-address ":9001"
    environment:
      MINIO_ROOT_USER: minioadmin
      MINIO_ROOT_PASSWORD: minioadmin
    ports:
      - "9000:9000"
      - "9001:9001"
    volumes:
      - minio_data:/data

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"

  mailpit:
    image: axllent/mailpit
    ports:
      - "1025:1025"
      - "8025:8025"

  control-service:
    build:
      context: .
      dockerfile: services/control-service/Dockerfile
      target: dev
    environment:
      DATABASE_URL: postgres://grc:grc@postgres:5432/grc?sslmode=disable
      MINIO_ENDPOINT: minio:9000
      MINIO_ACCESS_KEY: minioadmin
      MINIO_SECRET_KEY: minioadmin
      REDIS_URL: redis:6379
    ports:
      - "8081:8080"
    volumes:
      - ./services/control-service:/app
    depends_on:
      postgres:
        condition: service_healthy

  api-gateway:
    build:
      context: .
      dockerfile: apps/api-gateway/Dockerfile
      target: dev
    environment:
      CONTROL_SERVICE_URL: http://control-service:8080
      RISK_SERVICE_URL: http://risk-service:8080
    ports:
      - "8080:8080"
    volumes:
      - ./apps/api-gateway:/app
      - ./packages:/packages
    depends_on:
      - control-service

  web:
    build:
      context: .
      dockerfile: apps/web/Dockerfile
      target: dev
    environment:
      VITE_API_URL: http://localhost:8080
    ports:
      - "3000:3000"
    volumes:
      - ./apps/web:/app
      - ./packages:/packages
      - /app/node_modules

volumes:
  postgres_data:
  minio_data:
```

### 15.2 Quick Start

```bash
# Clone repo
git clone <repo-url> && cd unified-grc-platform

# Start everything
docker compose up --build

# In another terminal, run migrations and seed data
make migrate
make seed

# Or reset to full demo scenario
make demo-reset

# Access points:
# - App:           http://localhost:3000
# - API Docs:      http://localhost:8080/docs
# - Mailpit:       http://localhost:8025
# - MinIO Console: http://localhost:9001
```

---

*This document is updated whenever concrete implementation decisions change. ADRs should be written for any deviation from the patterns described here.*
