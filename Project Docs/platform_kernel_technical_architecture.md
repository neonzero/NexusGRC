# Platform Kernel Technical Architecture

**Version:** 1.0  
**Status:** Draft  
**Product:** Unified Governance, Risk, Compliance, Audit, and Operational Resilience Platform  
**Scope:** Phase 0 platform infrastructure and shared kernel services  
**Source of Truth:** `Project Docs/unified_grc_PRD.md`

---

## 1. Purpose

This document defines the Phase 0 technical architecture for the Unified GRC Platform Kernel. It translates the PRD into implementation boundaries, technology choices, event-driven communication patterns, multi-tenancy rules, authorization design, auditability requirements, and the graph-readiness model.

The kernel exists to ensure the platform becomes the most integrated GRC solution in the market, not a loose collection of module features. Risk, Compliance, Audit, Evidence, Issues, Actions, Workflows, Events, Authorization, and Relationships must be built on shared services from the beginning.

---

## 2. Phase 0 Objectives

Phase 0 establishes the infrastructure spine required before building broad module functionality.

Phase 0 must deliver:

- Tenant and identity foundation
- RBAC and ABAC authorization from the start
- Central taxonomy and configuration model
- Unified entity registry
- Graph-ready relationship model
- Workflow engine foundation
- Evidence metadata and storage integration
- Append-only audit trail and event backbone
- API gateway / BFF foundation
- Event-driven projection and notification patterns
- Search-ready and reporting-ready read models
- Local development, CI, observability, and operational controls

Phase 0 should avoid overbuilding future modules, but it must not defer the shared kernel concepts that make the product integrated.

---

## 3. Architectural Principles

1. **Integration before breadth:** build shared primitives and cross-module journeys before feature depth inside any one module.
2. **Controls are platform objects:** controls are not copied into Risk, Compliance, or Audit.
3. **Relationships are first-class:** object links carry metadata, approval status, effective dates, evidence references, tenant scope, and event history.
4. **ABAC starts in Phase 0:** authorization must consider tenant, role, object ownership, assignment, region, business unit, sensitivity, workflow state, and action.
5. **Auditability is native:** material changes, access attempts, workflow transitions, exports, evidence downloads, and policy decisions emit immutable events.
6. **Graph-ready now, graph projection later:** store relationships in PostgreSQL first, then project into a graph store when traversal or visualization needs justify it.
7. **Event backbone is authoritative for audit history:** Kafka provides the append-only audit/event log, with durable retention and replayable consumers.
8. **Tenant isolation is enforced at multiple layers:** API, service, policy, database, event, storage, search, and reporting layers must all carry tenant context.
9. **Contracts are explicit:** OpenAPI contracts, event schemas, and policy contracts are part of the architecture, not implementation afterthoughts.
10. **Operational simplicity matters:** Phase 0 should be deployable, observable, testable, and recoverable.

---

## 4. High-Level Architecture

```mermaid
flowchart LR
  UI["Web App"]
  BFF["API Gateway / BFF"]
  AUTH["Authorization Service\nOPA Policy Engine"]
  ID["Identity Service"]
  TAX["Taxonomy Service"]
  REG["Entity Registry Service"]
  GRAPH["Entity Graph Service"]
  WF["Workflow Service"]
  EVID["Evidence Service"]
  AUDIT["Audit Trail Service"]
  SEARCH["Search Projection"]
  REPORT["Reporting Projection"]
  DB[("PostgreSQL\nOperational Store")]
  KAFKA[("Kafka\nAppend-Only Event Log")]
  OBJ[("Object Storage\nS3 / MinIO")]
  GDB[("Graph Store\nLater Projection")]

  UI --> BFF
  BFF --> AUTH
  BFF --> ID
  BFF --> TAX
  BFF --> REG
  BFF --> GRAPH
  BFF --> WF
  BFF --> EVID
  BFF --> AUDIT

  ID --> DB
  TAX --> DB
  REG --> DB
  GRAPH --> DB
  WF --> DB
  EVID --> DB
  EVID --> OBJ
  AUTH --> DB
  AUDIT --> KAFKA

  ID --> KAFKA
  TAX --> KAFKA
  REG --> KAFKA
  GRAPH --> KAFKA
  WF --> KAFKA
  EVID --> KAFKA
  AUTH --> KAFKA

  KAFKA --> SEARCH
  KAFKA --> REPORT
  KAFKA --> GDB
  SEARCH --> DB
  REPORT --> DB
```

---

## 5. Phase 0 Service Boundaries

### 5.1 API Gateway / BFF

**Purpose:** frontend-facing orchestration, request normalization, tenant resolution, authentication enforcement, response shaping, and API aggregation.

Responsibilities:

- Resolve tenant from subdomain, header, or authenticated user context.
- Validate authentication tokens.
- Attach tenant ID, user ID, roles, request ID, and correlation ID to downstream requests.
- Call OPA authorization checks before sensitive operations where gateway-level checks are appropriate.
- Expose REST APIs described by OpenAPI 3.1 contracts.
- Aggregate relationship-heavy views for frontend screens.
- Normalize API response envelopes and error formats.
- Emit API access and security-relevant events.

Does not own:

- Business domain state.
- Policy decisions.
- Event retention.
- Evidence file storage.

Technology:

- Node.js with TypeScript.
- OpenAPI-generated types and clients.
- Structured logging with request and correlation IDs.

### 5.2 Identity and Access Service

**Purpose:** manage users, groups, roles, assignments, tenant membership, authentication integration metadata, and identity lifecycle.

Responsibilities:

- Users and tenant memberships.
- Role assignments.
- Group/team assignments.
- Persona templates for MVP users.
- SSO/MFA readiness metadata.
- Service accounts and integration identities.
- User lifecycle events.
- Identity attributes used by ABAC decisions.

Key entities:

- User
- TenantMembership
- Role
- Group
- ServiceAccount
- IdentityProviderConfig

Events:

- UserCreated
- UserActivated
- UserDeactivated
- RoleAssigned
- RoleRemoved
- TenantMembershipChanged
- ServiceAccountCreated

### 5.3 Authorization Service

**Purpose:** centralize policy evaluation using OPA and enforce RBAC plus ABAC from Phase 0.

Responsibilities:

- Provide a policy decision API.
- Evaluate RBAC and ABAC decisions.
- Store and version policy bundles.
- Record policy decision logs.
- Support object-specific permission checks.
- Support policy simulation for admins.
- Provide explainable denial reasons for audit and admin workflows.

Technology:

- OPA policy engine.
- Rego policy bundles stored and versioned in repository and deployed through CI/CD.
- Policy decision logs persisted to PostgreSQL and emitted to Kafka for audit.

Initial policy inputs:

- Tenant ID
- User ID
- Roles
- Groups
- Business unit
- Region
- Object type
- Object ID
- Object owner
- Object business unit
- Object region
- Sensitivity label
- Workflow state
- Assignment state
- Action
- Request context

Initial actions:

- create
- read
- update
- delete
- link
- approve
- reject
- assign
- export
- download_evidence
- view_audit_trail
- administer_policy

### 5.4 Tenant Configuration Service

**Purpose:** manage tenant-level settings and configuration that affect platform behavior.

Responsibilities:

- Tenant lifecycle and status.
- Tenant feature flags.
- Regional and business unit configuration.
- Default taxonomy selections.
- Retention policies.
- Evidence storage configuration.
- Workflow configuration defaults.
- Import/export constraints.

Key entities:

- Tenant
- TenantConfig
- FeatureFlag
- RetentionPolicy
- StoragePolicy

### 5.5 Taxonomy Service

**Purpose:** provide reusable classification structures across Risk, Compliance, Audit, Evidence, Issues, Workflows, and Reporting.

Responsibilities:

- Risk categories.
- Control types and frequencies.
- Obligation domains.
- Issue severity and root-cause categories.
- Business units and organization hierarchy labels.
- Regulatory domains and jurisdictions.
- Evidence sensitivity labels.
- Workflow status labels.
- Import template mappings.

Key principle:

Taxonomies must be shared across modules where possible. Avoid module-local category models unless the taxonomy is truly module-specific.

Events:

- TaxonomyCreated
- TaxonomyTermAdded
- TaxonomyTermUpdated
- TaxonomyTermRetired

### 5.6 Entity Registry Service

**Purpose:** maintain a central registry of all platform object types and object instances.

Responsibilities:

- Register core object types.
- Assign and validate ULIDs.
- Maintain object metadata used by search, relationships, workflow, authorization, and audit.
- Provide generic lookup by object ID and type.
- Support object lifecycle metadata.
- Prevent orphaned relationships and workflow tasks.

Initial object types:

- Tenant
- User
- Role
- OrganizationUnit
- Process
- Risk
- Control
- Obligation
- Policy
- Assessment
- RCSA
- AuditUniverseEntity
- AuditEngagement
- TestProcedure
- Evidence
- Finding
- Issue
- ActionPlan
- WorkflowInstance
- Task
- Comment
- Event
- TaxonomyTerm

### 5.7 Entity Graph Service

**Purpose:** manage relationships and impact traversal across GRC objects.

Responsibilities:

- Create, approve, reject, retire, and query relationships.
- Store relationship metadata in PostgreSQL.
- Support 1-hop and multi-hop impact analysis.
- Enforce relationship visibility through authorization checks.
- Emit relationship change events.
- Produce graph projection events for future graph database consumers.

MVP storage:

- PostgreSQL `relationships` table.
- Source and target indexes.
- Relationship type indexes.
- Effective-date and status indexes.

Later projection:

- Kafka consumer builds graph projection in Neo4j, Amazon Neptune, or equivalent.
- Graph projection is read-only at first.
- PostgreSQL remains operational relationship truth until an ADR changes ownership.

### 5.8 Workflow Service

**Purpose:** centralize assignments, reviews, approvals, escalations, SLAs, and status transitions.

Responsibilities:

- Workflow templates.
- Workflow instances.
- Task assignment and delegation.
- Due dates and escalations.
- Approval/rejection decisions.
- Workflow comments and attachments.
- SLA tracking.
- Workflow transition events.
- Cross-module workflow reuse.

Initial templates:

- Risk approval
- RCSA completion
- Control approval
- Obligation mapping approval
- Compliance gap remediation
- Audit engagement approval
- Audit finding approval
- Management response
- Action plan approval
- Issue closure
- Evidence request and approval

### 5.9 Evidence Service

**Purpose:** manage reusable evidence metadata, object storage access, versioning, authorization, and access logging.

Responsibilities:

- Evidence metadata.
- Presigned upload/download URLs.
- Versioning.
- Checksums and file metadata.
- Legal hold and retention tags.
- Evidence requests.
- Evidence linking to any supported object.
- Evidence access authorization checks.
- Evidence download and reuse events.

Storage:

- PostgreSQL for metadata.
- MinIO for local development.
- AWS S3 with Object Lock / WORM for production.

Required controls:

- Download authorization through OPA.
- Short-lived access URLs.
- Download events.
- Version preservation.
- Legal hold enforcement.
- Retention policy enforcement.

### 5.10 Audit Trail Service

**Purpose:** provide immutable, queryable, tenant-scoped audit history built from Kafka events.

Responsibilities:

- Own audit event schemas and envelope validation.
- Consume Kafka topics into queryable audit projections.
- Expose audit trail APIs by tenant, object, user, event type, date range, correlation ID, and workflow instance.
- Preserve event immutability.
- Support reconstruction of material changes.
- Support export of permitted audit history.

Technology:

- Kafka as append-only event log.
- PostgreSQL audit projection tables for query APIs.
- Optional object storage archival for long-term event retention snapshots.

### 5.11 Notification Service

**Purpose:** send in-app and email notifications based on workflow, event, and SLA triggers.

Responsibilities:

- Task assignment notifications.
- Due-soon and overdue notifications.
- Approval requested notifications.
- Evidence requested/rejected notifications.
- Finding assigned notifications.
- Action plan overdue notifications.
- Issue closure notifications.
- Risk review due notifications.

Pattern:

- Consume Kafka events.
- Apply notification rules.
- Write notification records.
- Send email through provider.

### 5.12 Search Projection Service

**Purpose:** provide permission-aware search across platform objects.

MVP:

- PostgreSQL full-text search.
- Search projections updated from domain events.

Later:

- OpenSearch or Elasticsearch if search needs exceed PostgreSQL.

Responsibilities:

- Maintain search vectors / search documents.
- Include tenant ID, object type, object ID, title, summary, status, owner, business unit, severity, and updated timestamp.
- Apply authorization filtering before returning results.

---

## 6. Data Architecture

### 6.1 Stores

| Store | Phase 0 Role | Notes |
|---|---|---|
| PostgreSQL | Operational truth | Tenant-scoped current state, workflow state, entity registry, relationships, policy decision logs, audit projections. |
| Kafka | Append-only audit/event backbone | Immutable event stream, replay, projections, notifications, graph projection later. |
| Object Storage | Evidence file truth | MinIO locally, AWS S3 with Object Lock in production. |
| Graph Store | Later relationship projection | Introduced after graph query needs justify it. |
| Search Index | MVP in PostgreSQL, later dedicated | PostgreSQL full-text first, OpenSearch/Elasticsearch later. |

### 6.2 Identifier Strategy

- Use ULIDs for application-level object identifiers.
- Every tenant-owned record includes `tenant_id`.
- Every event includes tenant ID, aggregate ID, aggregate type, actor ID, timestamp, correlation ID, and causation ID.
- Every relationship includes source object, target object, relationship type, status, effective dates, and audit metadata.

### 6.3 Core Table Patterns

All core tenant-owned tables should include:

- `id`
- `tenant_id`
- `created_at`
- `created_by`
- `updated_at`
- `updated_by`
- `deleted_at`
- `valid_from`
- `valid_to`
- `version`

These fields support tenancy, auditability, soft deletion, temporal reporting, and optimistic locking.

### 6.4 Relationship Table

The MVP relationship model uses one generic relationship table.

Required fields:

- `id`
- `tenant_id`
- `source_id`
- `source_type`
- `target_id`
- `target_type`
- `relationship_type`
- `status`
- `metadata`
- `approved_by`
- `approved_at`
- `effective_from`
- `effective_to`
- `evidence_refs`
- `created_at`
- `created_by`
- `version`

Required indexes:

- `(tenant_id, source_type, source_id, status)`
- `(tenant_id, target_type, target_id, status)`
- `(tenant_id, relationship_type, status)`
- `(tenant_id, effective_from, effective_to)`

### 6.5 Event Envelope

All Kafka events must use a common envelope.

```json
{
  "eventId": "01H00000000000000000000000",
  "eventType": "ControlEffectivenessChanged",
  "eventVersion": "1.0",
  "tenantId": "01H00000000000000000000001",
  "aggregateId": "01H00000000000000000000002",
  "aggregateType": "Control",
  "actorId": "01H00000000000000000000003",
  "actorRole": "ControlOwner",
  "timestamp": "2026-05-02T08:00:00Z",
  "correlationId": "8d2c56ba-2ad3-4d2e-8a1d-3f22209dfc20",
  "causationId": "01H00000000000000000000004",
  "sourceService": "control-service",
  "requestId": "01H00000000000000000000005",
  "sourceIp": "10.0.0.10",
  "policyDecisionId": "01H00000000000000000000006",
  "workflowInstanceId": "01H00000000000000000000007",
  "beforeHash": "sha256:...",
  "afterHash": "sha256:...",
  "payload": {},
  "schemaRef": "grc.events.control-effectiveness-changed.v1"
}
```

---

## 7. Event-Driven Communication

### 7.1 Kafka Topic Strategy

Initial topics:

| Topic | Purpose |
|---|---|
| `grc.identity.events` | User, role, membership, and service account events. |
| `grc.taxonomy.events` | Taxonomy and term changes. |
| `grc.entity.events` | Entity registry events. |
| `grc.relationship.events` | Relationship creation, approval, rejection, retirement. |
| `grc.workflow.events` | Workflow and task lifecycle events. |
| `grc.evidence.events` | Evidence upload, versioning, linking, download, approval, rejection. |
| `grc.authorization.events` | Policy decisions, denials, policy changes. |
| `grc.audit.events` | Canonical audit stream for immutable retention. |
| `grc.integration.events` | Import/export and external integration activity. |

Partitioning:

- Partition by `tenantId` plus aggregate ID where ordering per tenant/object matters.
- Preserve ordering for events affecting the same aggregate.

Retention:

- Audit topics must use long retention aligned to customer and regulatory requirements.
- Operational projection topics may use shorter retention if replay is possible from audit topics.

### 7.2 Event Publishing Pattern

Phase 0 services should use an outbox pattern.

Flow:

1. Service validates command and authorization.
2. Service writes operational state and outbox row in PostgreSQL in one transaction.
3. Outbox publisher sends event to Kafka.
4. Publisher marks outbox row as published.
5. Audit Trail Service consumes the event and writes query projection.
6. Other projection services update search, dashboard, notification, and future graph read models.

This avoids losing audit events when business state changes succeed.

### 7.3 Command vs. Event Boundaries

Synchronous APIs should be used for user commands requiring immediate validation:

- Create control
- Link control to risk
- Request evidence
- Approve obligation mapping
- Complete workflow task

Events should be used for side effects and projections:

- Update dashboard counters
- Send notification
- Update audit projection
- Update search projection
- Recalculate impact analysis cache
- Project relationships into graph store later

### 7.4 Idempotency

Event consumers must be idempotent.

Requirements:

- Store consumed event IDs per consumer.
- Avoid duplicate notifications and duplicate read-model rows.
- Use deterministic projection keys where possible.
- Retry transient failures with backoff.
- Route poison messages to a dead-letter topic.

---

## 8. Authorization Architecture

### 8.1 Model

Authorization combines:

- RBAC for broad capabilities.
- ABAC for object-level and context-aware decisions.
- Relationship-aware checks for assignment, ownership, engagement team access, evidence links, and future case team restrictions.

### 8.2 OPA Decision Flow

```mermaid
sequenceDiagram
  participant U as User
  participant B as API Gateway / BFF
  participant S as Domain Service
  participant A as Authorization Service / OPA
  participant D as PostgreSQL
  participant K as Kafka

  U->>B: Request action
  B->>B: Resolve tenant and identity
  B->>S: Command with tenant/user context
  S->>D: Load object attributes
  S->>A: Evaluate policy input
  A-->>S: Allow or deny with reason
  S->>K: Emit policy decision event
  alt Allow
    S->>D: Commit state and outbox event
    S-->>B: Success
  else Deny
    S-->>B: 403 Problem Details
  end
```

### 8.3 ABAC Attributes

Policy decisions must support:

- User tenant
- User role
- User groups
- User region
- User business unit
- User assignments
- Object tenant
- Object type
- Object owner
- Object region
- Object business unit
- Object sensitivity
- Object status
- Workflow state
- Relationship to object
- Action type
- Request source
- Export/download flag

### 8.4 Enforcement Points

Authorization must be enforced at:

- API gateway for coarse route access.
- Domain services for object-level decisions.
- Evidence service before generating upload/download URLs.
- Search service before returning results.
- Reporting and export APIs before returning data.
- Workflow service before task actions.
- Admin APIs before policy, role, and tenant changes.
- Background jobs before cross-object side effects where user context matters.

---

## 9. Multi-Tenancy Model

### 9.1 Strategy

Phase 0 uses shared database, shared schema multi-tenancy.

Requirements:

- Every tenant-owned row includes `tenant_id`.
- PostgreSQL Row-Level Security should be enabled for tenant-owned operational tables where practical.
- API gateway resolves tenant context.
- Services propagate tenant context to database, Kafka, object storage, logs, metrics, and traces.
- Kafka events include tenant ID.
- Object storage paths include tenant partitioning.
- Search and reporting projections include tenant ID.

### 9.2 Tenant Resolution

Supported tenant resolution methods:

- Subdomain, such as `tenant-a.grc.example`.
- Authenticated identity claim.
- `X-Tenant-ID` header for internal service calls only.

External requests should not be trusted solely on tenant headers.

### 9.3 Tenant Isolation Layers

| Layer | Isolation Control |
|---|---|
| API Gateway | Tenant resolution and token validation. |
| Services | Tenant-scoped repositories and authorization checks. |
| PostgreSQL | `tenant_id` and RLS policies. |
| Kafka | Tenant ID in event envelope and partitioning strategy. |
| Object Storage | Tenant-prefixed object keys and bucket policy controls. |
| Search | Tenant-scoped projection documents and permission filters. |
| Reporting | Tenant-scoped datasets and authorization checks. |
| Logs/Traces | Tenant ID included for audit and debugging. |

### 9.4 Single-Tenant Migration Path

Strategic customers may require single-tenant deployments.

Migration path:

1. Export tenant-scoped PostgreSQL data.
2. Restore to dedicated database or schema.
3. Provision dedicated object storage prefix or bucket.
4. Create tenant-scoped Kafka topics or isolate through deployment environment.
5. Preserve the same application-level tenant context.
6. Keep APIs and domain model unchanged.

---

## 10. Graph-Ready Architecture

### 10.1 Phase 0 Approach

Phase 0 stores relationships in PostgreSQL and exposes graph-style traversal through the Entity Graph Service.

This supports:

- Control to risk impact.
- Control to obligation coverage.
- Control to audit test history.
- Finding to issue and action plan traceability.
- Evidence reuse visibility.
- Relationship approval history.

### 10.2 Later Graph Projection

A dedicated graph store should be introduced as a projection, not as the initial system of record.

Trigger criteria:

- Relationship traversal regularly exceeds the 10-second performance target.
- Users require interactive multi-hop graph visualization at enterprise scale.
- Impact analysis requires complex path algorithms.
- Relationship recommendations or advanced analytics require graph-native queries.

Projection flow:

1. Entity Graph Service writes relationship truth to PostgreSQL and emits relationship events.
2. Kafka retains relationship events.
3. Graph Projection Service consumes events.
4. Graph Projection Service writes nodes and edges into Neo4j, Amazon Neptune, or equivalent.
5. Graph APIs can read from projection for complex queries.
6. PostgreSQL remains source of operational truth unless an ADR changes ownership.

---

## 11. Evidence Architecture

### 11.1 Upload Flow

1. User requests evidence upload.
2. Evidence Service calls OPA for authorization.
3. Evidence Service creates pending evidence metadata.
4. Evidence Service returns presigned upload URL.
5. User uploads file to object storage.
6. Evidence Service verifies checksum and metadata.
7. Evidence Service finalizes evidence version.
8. EvidenceUploaded event is emitted to Kafka.

### 11.2 Download Flow

1. User requests evidence download.
2. Evidence Service loads evidence metadata and relationship context.
3. Evidence Service calls OPA for `download_evidence`.
4. If allowed, Evidence Service emits EvidenceDownloaded event and returns short-lived URL.
5. If denied, Evidence Service emits UserAccessDenied / EvidenceAccessDenied event.

### 11.3 Retention and Legal Hold

Requirements:

- S3 Object Lock / WORM in production.
- Legal hold flag in evidence metadata.
- Retention tag and expiration date.
- No physical deletion while retention or legal hold is active.
- All access and lifecycle changes are evented.

---

## 12. Workflow Architecture

Workflow is a shared kernel service, not a module feature.

### 12.1 Workflow State

Workflow state is stored in PostgreSQL.

Core entities:

- WorkflowTemplate
- WorkflowStep
- WorkflowInstance
- Task
- TaskAssignment
- WorkflowComment
- WorkflowTransition

### 12.2 Workflow Events

Required events:

- WorkflowStarted
- TaskAssigned
- TaskDelegated
- TaskCompleted
- ApprovalRequested
- ApprovalGranted
- ApprovalRejected
- WorkflowEscalated
- WorkflowCompleted
- WorkflowCancelled

### 12.3 Integration Points

Workflow Service must integrate with:

- Authorization Service for action checks.
- Notification Service for assignments and escalations.
- Audit Trail Service through Kafka events.
- Entity Registry for object references.
- Evidence Service for attachments and evidence requests.

---

## 13. API Contracts

Phase 0 APIs must be defined in OpenAPI 3.1 before implementation.

Initial API groups:

- Tenant
- Identity
- Role and Permission
- Authorization decision
- Taxonomy
- Entity registry
- Relationship graph
- Workflow
- Evidence metadata
- Audit trail
- Search
- Import/export foundation

Standard API requirements:

- Consistent response envelope.
- RFC 7807 Problem Details errors.
- Pagination for list endpoints.
- Filtering by tenant-scoped fields.
- Request ID and correlation ID.
- Authorization errors do not leak object existence where policy forbids visibility.

---

## 14. Observability

Phase 0 services must support production-grade observability from the beginning.

### 14.1 Logging

Use JSON structured logs with:

- timestamp
- level
- service
- environment
- version
- message
- requestId
- correlationId
- tenantId
- userId
- path
- method
- statusCode
- durationMs

### 14.2 Tracing

Use OpenTelemetry for:

- HTTP requests
- OPA policy decisions
- PostgreSQL queries
- Kafka publish and consume operations
- object storage operations
- workflow transitions
- background jobs

### 14.3 Metrics

Required metrics:

- HTTP request count and latency
- database query latency
- Kafka publish latency
- Kafka consumer lag
- authorization decisions by allow/deny
- evidence upload/download counts
- workflow task aging
- relationship traversal latency
- import validation and commit counts
- audit projection lag

### 14.4 Health Checks

Every service exposes:

- `GET /health/live`
- `GET /health/ready`
- `GET /health/deep`

Readiness must check required dependencies such as PostgreSQL, Kafka, OPA, and object storage.

---

## 15. Deployment Architecture

### 15.1 Local Development

Local stack:

- PostgreSQL
- Kafka or Redpanda-compatible local broker
- OPA
- MinIO
- Mailpit
- API Gateway / BFF
- Kernel services
- Web app

Recommended command:

```bash
docker compose up --build
```

### 15.2 Production Target

Recommended production baseline:

- AWS managed PostgreSQL through RDS.
- AWS MSK or compatible managed Kafka.
- AWS S3 with Object Lock.
- OPA deployed as sidecar or centralized policy service.
- Containerized services on ECS/Fargate or EKS depending on team maturity and scaling needs.
- Centralized logs, metrics, and traces.

### 15.3 Environment Separation

Required environments:

- Local
- CI
- Development
- Staging
- Production

Staging must support the Vendor Payment Management killer demo dataset.

---

## 16. Phase 0 Delivery Plan

### 16.1 Phase 0A - Architecture Spine

Deliverables:

- Repository structure and service scaffolding.
- Docker Compose local stack.
- OpenAPI contract structure.
- Tenant model.
- Identity model.
- Entity registry model.
- Taxonomy model.
- PostgreSQL migrations.
- Kafka topic definitions.
- Shared event envelope library.
- Basic CI pipeline.

### 16.2 Phase 0B - Trust Layer

Deliverables:

- OPA authorization service.
- Initial RBAC/ABAC policies.
- Policy decision API.
- Policy decision logs.
- Tenant RLS policies.
- Append-only Kafka audit event stream.
- Audit Trail Service projection.
- Evidence access logging foundation.

### 16.3 Phase 0C - Relationship Layer

Deliverables:

- Unified relationship table.
- Entity Graph Service APIs.
- Relationship approval states.
- Relationship events.
- Impact analysis queries.
- Relationship panel API support.
- Graph projection event schema.
- ADR for graph projection extraction criteria.

---

## 17. Security Requirements

Phase 0 security requirements:

- Tenant isolation at API, service, database, event, search, reporting, and storage layers.
- RBAC and ABAC authorization from the start.
- OPA policy decision logging.
- Evidence download authorization.
- Export authorization.
- Admin action logging.
- Encryption in transit.
- Encryption at rest.
- Secrets stored outside source code.
- Service-to-service authentication readiness.
- Least-privilege database accounts.
- Kafka topic ACL readiness.

---

## 18. Architecture Decision Records

Create ADRs before production implementation for:

1. PostgreSQL operational store and graph-ready relationship table.
2. Kafka as append-only audit/event backbone.
3. OPA for RBAC/ABAC authorization from Phase 0.
4. OpenAPI-first REST API contract strategy.
5. Multi-tenancy through shared schema plus tenant ID and RLS.
6. Evidence storage through MinIO locally and S3 Object Lock in production.
7. Graph projection layer timing and extraction criteria.
8. Service boundary ownership and monorepo/package structure.
9. Deployment path: ECS/Fargate versus EKS.

---

## 19. Phase 0 Acceptance Criteria

Phase 0 is complete when:

- Tenants, users, roles, taxonomies, entity registry, relationships, workflow, evidence metadata, and audit trail services exist behind documented APIs.
- Every tenant-owned record includes tenant ID.
- Tenant isolation is enforced through service checks and database policy where practical.
- OPA evaluates authorization decisions for object-level actions.
- Authorization denials are logged and emitted as events.
- Business actions emit Kafka events using the standard envelope.
- Audit Trail Service can query events by tenant, object, user, event type, date range, and correlation ID.
- Evidence upload/download flows enforce authorization and emit events.
- Relationships can be created, approved, queried, and traversed.
- Graph projection events are available even if no graph database is deployed yet.
- Workflow tasks can be assigned, completed, approved, rejected, and audited.
- OpenAPI contracts exist for Phase 0 APIs.
- Local stack starts with one documented command.
- Observability is present for HTTP, PostgreSQL, Kafka, OPA, and object storage calls.

---

## 20. Open Questions

These should be resolved through ADRs or implementation planning:

- Should OPA run as a centralized service, sidecar, or embedded library for Phase 0?
- Should Kafka be AWS MSK, Confluent Cloud, Redpanda, or another compatible broker?
- What retention period is required for audit event topics by target customer segment?
- Should audit events be cryptographically signed in MVP or prepared for signing later?
- Should PostgreSQL RLS be enabled for all tenant-owned tables immediately or introduced table by table?
- Which graph store is preferred for the later projection layer: Neo4j, Amazon Neptune, or another managed graph service?
- Should search remain PostgreSQL-only through MVP 1.0 or should OpenSearch be introduced in staging before launch?

