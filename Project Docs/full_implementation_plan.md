# NexusGRC Full Implementation Plan

**Version:** 1.0  
**Status:** Draft  
**Product:** NexusGRC Unified GRC Platform  
**Source Documents:** `unified_grc_PRD.md`, `architecture.md`, `platform_kernel_technical_architecture.md`  
**Conflict Rule:** `architecture.md` is authoritative where the source documents conflict.  

---

## 1. Executive Summary

This document converts the NexusGRC PRD and architecture documents into an execution roadmap for building the MVP.

The primary product objective is to build the most integrated GRC solution in the market. Implementation must avoid creating separate Risk, Compliance, and Audit silos. Shared controls, relationships, evidence, workflow, issues, action plans, authorization, audit events, dashboards, and search are platform primitives.

The MVP uses a pragmatic architecture:

- PostgreSQL-first operational store.
- Embedded RBAC/ABAC authorization in the application layer for MVP.
- Transactional outbox and event table for MVP eventing.
- PostgreSQL relationship traversal for MVP graph behavior.
- OpenAPI-first REST APIs.
- Go backend services.
- Node.js/TypeScript API Gateway/BFF.
- React + TypeScript + Vite frontend.
- MinIO locally and S3 Object Lock in production for evidence.

Target extraction paths remain explicit:

- OPA or SpiceDB for dedicated authorization.
- Kafka-compatible event bus for high-volume streaming and external subscriptions.
- Neo4j, Amazon Neptune, or equivalent graph store for graph projection.
- OpenSearch or Elasticsearch for advanced search.
- EKS when orchestration complexity justifies Kubernetes.

---

## 2. Implementation Principles

1. **Integration before breadth:** build cross-module journeys before isolated module depth.
2. **Control is shared:** never duplicate controls inside Risk, Compliance, or Audit.
3. **Evidence is reusable:** upload once, link many times, authorize every access.
4. **Relationships are first-class:** relationship records include metadata, status, approval, effective dates, evidence references, tenant scope, and event history.
5. **Workflow is centralized:** approvals, assignments, escalations, evidence requests, remediation, and closure use the shared workflow service.
6. **ABAC starts immediately:** MVP authorization must consider tenant, role, ownership, assignment, region, business unit, sensitivity, workflow state, and action.
7. **Every material action emits an event:** business changes, workflow transitions, relationship changes, evidence access, exports, imports, authorization denials, and admin changes are evented.
8. **Tenant isolation is non-negotiable:** enforce tenant context in API, services, database queries, search, exports, reports, events, and evidence access.
9. **Contracts before implementation:** OpenAPI contracts and event schemas are written before frontend/backend implementation for each surface.
10. **Extraction paths are planned, not premature:** design for OPA, Kafka, graph DB, OpenSearch, and EKS, but do not deploy them in MVP unless release criteria require them.

---

## 3. Technical Baseline

### 3.1 Repository Structure

Create a monorepo with these top-level areas:

```text
apps/
  web/
  api-gateway/
services/
  identity/
  taxonomy/
  entity-registry/
  entity-graph/
  workflow/
  evidence/
  audit-trail/
  risk/
  control/
  compliance/
  audit/
  issue-action/
packages/
  ui/
  api-client/
  auth/
  events/
  config/
  testing/
api-specs/
migrations/
queries/
seed/
demo/
docs/
```

### 3.2 Technology Choices

| Area | MVP Choice | Extraction Path |
|---|---|---|
| Backend domain services | Go | Keep; split services only when operationally needed. |
| API Gateway / BFF | Node.js + TypeScript | Keep or consolidate later if complexity demands. |
| Frontend | React + TypeScript + Vite | Keep. |
| API contracts | OpenAPI 3.1 | Keep; add GraphQL BFF only if relationship-heavy UI needs it. |
| Database | PostgreSQL 15+ | Read replicas, partitioning, or sharding later. |
| DB access | SQLC | Keep for type-safe queries. |
| Authorization | Embedded RBAC/ABAC using Casbin or Oso style policies | OPA or SpiceDB when policy scale demands it. |
| Events | PostgreSQL event/outbox tables + relay worker | Kafka-compatible event bus later. |
| Relationship graph | PostgreSQL unified relationship table | Neo4j/Neptune graph projection later. |
| Evidence storage | MinIO local, S3 Object Lock production | Keep. |
| Search | PostgreSQL full-text search | OpenSearch/Elasticsearch later. |
| Local dev | Docker Compose | Keep. |
| Production deploy | ECS/Fargate or EC2 for MVP | EKS when orchestration needs justify it. |

### 3.3 Core Data Standards

All core tenant-owned tables must include:

- `id` as ULID.
- `tenant_id`.
- `created_at`, `created_by`.
- `updated_at`, `updated_by`.
- `deleted_at`.
- `valid_from`, `valid_to`.
- `version` for optimistic locking.

All APIs must propagate:

- tenant ID.
- user ID.
- roles/groups.
- request ID.
- correlation ID.
- actor context for events and audit trails.

---

## 4. Phase 0A - Architecture Spine

### 4.1 Scope

Build the repository, local stack, contracts, schema foundation, tenant model, identity model, taxonomy model, and entity registry.

### 4.2 Engineering Epics

1. **Monorepo Foundation**
   - Create the repository structure defined in Section 3.
   - Add package/workspace configuration.
   - Add Go module structure.
   - Add TypeScript workspace structure.
   - Add baseline lint/test/build commands.

2. **Local Development Stack**
   - Add Docker Compose for PostgreSQL, MinIO, Redis if needed, Mailpit, API Gateway, backend services, and web app.
   - Add Makefile commands for `dev`, `test`, `lint`, `migrate`, `seed`, `demo-reset`, `generate`, and `clean`.
   - Add local environment templates.

3. **OpenAPI Contract Foundation**
   - Create `api-specs` layout.
   - Define shared schemas for ULID, TenantID, audit metadata, pagination, problem details, request metadata, and timestamps.
   - Define initial contracts for Tenant, Identity, Role, Taxonomy, Entity Registry, Health, and Version APIs.
   - Add OpenAPI validation in CI.

4. **Database Foundation**
   - Add migration framework.
   - Add base tables for tenants, users, roles, groups, tenant memberships, taxonomies, taxonomy terms, entity types, and entity registry.
   - Add ULID generation conventions.
   - Add base indexes for tenant scope, status, ownership, and updated timestamp.
   - Add PostgreSQL RLS policies where practical for tenant-owned tables.

5. **Seed Data Foundation**
   - Add demo tenant.
   - Add users for CRO / ERM Lead, Compliance Officer, Internal Audit Director, Auditor, Control Owner, Executive, and Administrator.
   - Add default roles and role assignments.
   - Add base taxonomies for risk categories, control types, control frequency, obligation domains, issue severity, evidence sensitivity, and workflow status.

### 4.3 Required APIs

- `GET /health/live`
- `GET /health/ready`
- `GET /version`
- `POST /tenants`
- `GET /tenants/{id}`
- `POST /users`
- `GET /users`
- `POST /roles`
- `GET /roles`
- `POST /tenant-memberships`
- `GET /taxonomies`
- `POST /taxonomies`
- `GET /entity-types`
- `GET /entities/{type}/{id}`

### 4.4 Required Events

- TenantCreated
- UserCreated
- UserActivated
- UserDeactivated
- RoleCreated
- RoleAssigned
- TenantMembershipCreated
- TaxonomyCreated
- TaxonomyTermCreated
- EntityRegistered

In Phase 0A these may be written to the events table before the full relay worker exists.

### 4.5 Required Frontend Surfaces

- Login shell or mocked authenticated shell.
- Main app layout.
- Admin tenant/user/role list placeholders.
- Taxonomy list placeholder.
- Health/status screen for local development.

### 4.6 Required Tests

- Migration tests.
- Tenant-scoped repository tests.
- OpenAPI schema validation.
- API health checks.
- Seed data load test.
- Basic UI smoke test.

### 4.7 Dependencies

None. This is the first implementation phase.

### 4.8 Completion Checklist

- Local stack starts with one command.
- Database migrations run from a clean database.
- Seed data loads repeatably.
- OpenAPI specs validate in CI.
- Generated API types are available to frontend.
- Base tenant, user, role, taxonomy, and entity registry APIs work.
- Working tree has no generated file drift after `make generate`.

### 4.9 Acceptance Gate

Phase 0A is complete when a developer can clone the repo, run one setup command, start the stack, load seed data, open the web app, call base kernel APIs, and run the initial CI checks successfully.

---

## 5. Phase 0B - Trust Layer

### 5.1 Scope

Implement embedded RBAC/ABAC authorization, policy decision logging, tenant isolation enforcement, transactional outbox/events, audit trail projection, and evidence metadata foundation.

### 5.2 Engineering Epics

1. **Embedded Authorization**
   - Implement RBAC roles for Admin, Risk Manager, Compliance Officer, Audit Director, Auditor, Control Owner, Executive Viewer, and System Administrator.
   - Implement ABAC checks for tenant, role, business unit, region, ownership, assignment, sensitivity, workflow state, and action.
   - Add permission check API.
   - Add authorization middleware for API Gateway and service handlers.
   - Add backend enforcement for all protected operations.

2. **Policy Decision Logging**
   - Create policy decision table.
   - Log allow/deny decisions for sensitive actions.
   - Emit authorization events for denials, policy changes, evidence access, exports, and admin changes.

3. **Tenant Isolation**
   - Enforce tenant context in API Gateway.
   - Add repository helpers that require tenant ID.
   - Enable PostgreSQL RLS where practical.
   - Add denial behavior that does not leak object existence when visibility is forbidden.

4. **Event and Outbox Foundation**
   - Add events and outbox tables.
   - Implement event envelope builder.
   - Implement event relay worker.
   - Add idempotency tracking for event handlers.
   - Add event query API.

5. **Audit Trail Projection**
   - Build audit projection from event/outbox stream.
   - Add audit trail APIs by tenant, object, actor, event type, date range, and correlation ID.
   - Add activity timeline formatter.

6. **Evidence Metadata Foundation**
   - Add evidence metadata table.
   - Add evidence version table.
   - Add evidence link table.
   - Add presigned upload/download abstractions.
   - Add access logging events.

### 5.3 Required APIs

- `GET /permissions/check`
- `GET /audit/events`
- `GET /audit/objects/{type}/{id}`
- `POST /evidence`
- `GET /evidence/{id}`
- `POST /evidence/{id}/upload-url`
- `POST /evidence/{id}/download-url`
- `POST /events/replay` for local/admin use only

### 5.4 Required Database Changes

- policy decisions.
- events.
- outbox.
- event consumer offsets.
- audit projection.
- evidence metadata.
- evidence versions.
- evidence links.
- evidence access logs.

### 5.5 Required Events

- PermissionChecked
- UserAccessDenied
- PolicyDecisionLogged
- EventPublished
- EvidenceMetadataCreated
- EvidenceUploaded
- EvidenceDownloaded
- EvidenceLinked
- EvidenceVersionCreated

### 5.6 Required Frontend Surfaces

- Permission-aware route wrapper.
- Permission-aware button/action wrapper.
- Audit timeline component.
- Evidence side panel skeleton.
- Admin policy decision log view.

### 5.7 Required Tests

- RBAC allow/deny tests.
- ABAC ownership/assignment/region/sensitivity tests.
- Tenant isolation tests across API and repository layer.
- RLS behavior tests where enabled.
- Event/outbox transactional tests.
- Event relay idempotency tests.
- Audit trail query tests.
- Evidence upload/download authorization tests.

### 5.8 Dependencies

- Phase 0A tenant, identity, role, and entity registry foundations.

### 5.9 Completion Checklist

- Every protected API checks authorization.
- Authorization denials are evented and queryable.
- Event/outbox records are written in the same transaction as business changes.
- Audit trail projection can be queried by object.
- Evidence metadata and access logs are tenant-scoped.
- Tenant isolation tests pass.

### 5.10 Acceptance Gate

Phase 0B is complete when unauthorized access is blocked and logged, business actions cannot commit without corresponding audit events, and evidence metadata/access paths enforce tenant and ABAC controls.

---

## 6. Phase 0C - Relationship Layer

### 6.1 Scope

Implement unified relationships, relationship lifecycle, metadata, approval status, eventing, and MVP graph traversal.

### 6.2 Engineering Epics

1. **Unified Relationships Table**
   - Add source/target object references.
   - Add relationship type.
   - Add status: Pending, Active, Rejected, Retired.
   - Add metadata JSONB.
   - Add effective dates.
   - Add evidence references.
   - Add approval fields.
   - Add tenant and audit metadata.

2. **Entity Graph Service**
   - Implement create relationship.
   - Implement approve/reject relationship.
   - Implement retire relationship.
   - Implement relationship list by object.
   - Implement 1-hop and 2-hop traversal.
   - Implement impact analysis from risk, control, obligation, finding, and issue.

3. **Authorization and Visibility**
   - Enforce object-level authorization for both source and target.
   - Filter relationship results by what the user can see.
   - Log denied relationship access where sensitive.

4. **Graph Projection Readiness**
   - Define graph projection event schema.
   - Emit relationship events suitable for later Neo4j/Neptune projection.
   - Document extraction thresholds.

### 6.3 Required APIs

- `POST /relationships`
- `GET /relationships`
- `GET /objects/{type}/{id}/relationships`
- `POST /relationships/{id}/approve`
- `POST /relationships/{id}/reject`
- `POST /relationships/{id}/retire`
- `GET /objects/{type}/{id}/impact`

### 6.4 Required Database Changes

- relationships.
- relationship history if not fully represented through events.
- relationship type registry.
- relationship approval metadata.
- relationship traversal indexes.

### 6.5 Required Events

- RelationshipCreated
- RelationshipApproved
- RelationshipRejected
- RelationshipRetired
- ControlLinkedToRisk
- ControlLinkedToObligation
- EvidenceLinkedToObject
- GraphProjectionEventCreated

### 6.6 Required Frontend Surfaces

- Relationship panel.
- Relationship create dialog.
- Relationship approval actions.
- Basic impact analysis view.

### 6.7 Required Tests

- Relationship CRUD and lifecycle tests.
- Control-to-risk linking tests.
- Control-to-obligation mapping tests.
- Permission-aware relationship visibility tests.
- Impact traversal tests.
- Relationship event emission tests.

### 6.8 Dependencies

- Phase 0A entity registry.
- Phase 0B authorization and event/outbox.

### 6.9 Completion Checklist

- Relationships are tenant-scoped.
- Relationship APIs are permission-aware.
- Relationship changes emit events.
- 1-hop and 2-hop traversal works for core object types.
- Graph projection events are emitted but no graph database is required.

### 6.10 Acceptance Gate

Phase 0C is complete when controls can be linked to risks and obligations, those relationships are queryable and permission-aware, and relationship events can drive dashboards, audit trails, and future graph projections.

---

## 7. Phase 1 - Control, Risk, and RCSA

### 7.1 Scope

Build the shared control library, risk register, RCSA process, control effectiveness, issue creation from failed assessments, and initial risk/control dashboards.

### 7.2 Engineering Epics

1. **Shared Control Object**
   - Implement control CRUD.
   - Implement lifecycle: Draft, Submitted, Approved, Active, Under Review, Retired, Archived.
   - Implement effectiveness ratings.
   - Implement owner, business unit, process, type, frequency, preventive/detective/corrective, manual/automated, key/non-key.
   - Implement review dates and status transitions.

2. **Risk Register**
   - Implement risk CRUD.
   - Implement risk category, owner, business unit, process, appetite, trend, velocity, review date.
   - Implement inherent and residual risk scoring.
   - Link risks to controls through relationship service.

3. **RCSA**
   - Implement RCSA templates.
   - Implement assessment assignment.
   - Implement assessment submission.
   - Support evidence attachment.
   - Support reviewer approval/rejection.
   - Convert failed or weak responses into issues.

4. **Issue Foundation**
   - Implement issue CRUD required for RCSA output.
   - Link issue to risk, control, assessment, owner, due date, severity, and status.

5. **Risk and Control Dashboards**
   - Add dashboard projection tables.
   - Show top risks, heatmap data, weak controls, overdue reviews, and open issues.

### 7.3 Required APIs

- `POST /controls`
- `GET /controls`
- `GET /controls/{id}`
- `PATCH /controls/{id}`
- `POST /controls/{id}/submit`
- `POST /controls/{id}/approve`
- `POST /controls/{id}/effectiveness`
- `POST /risks`
- `GET /risks`
- `GET /risks/{id}`
- `PATCH /risks/{id}`
- `POST /risks/{id}/score`
- `POST /rcsa/templates`
- `POST /rcsa/assessments`
- `POST /rcsa/assessments/{id}/submit`
- `GET /dashboards/risk`
- `GET /dashboards/control-health`

### 7.4 Required Database Changes

- controls.
- risks.
- risk scores.
- RCSA templates.
- RCSA assessments.
- RCSA responses.
- issues foundation.
- dashboard projections.

### 7.5 Required Events

- ControlCreated
- ControlSubmitted
- ControlApproved
- ControlEffectivenessChanged
- RiskCreated
- RiskScoreChanged
- RiskApproved
- RCSATemplateCreated
- RCSAAssigned
- RCSASubmitted
- RCSAReviewed
- IssueCreated
- DashboardProjectionUpdated

### 7.6 Required Frontend Surfaces

- Control list.
- Control detail page with relationships, evidence, workflow, timeline, and issues.
- Risk list.
- Risk detail page.
- RCSA assessment form.
- Control owner task experience.
- Risk dashboard.
- Control health dashboard.

### 7.7 Required Tests

- Control lifecycle tests.
- Risk scoring tests.
- Control-to-risk relationship tests.
- RCSA assignment/submission/review tests.
- Failed RCSA to issue tests.
- Dashboard projection tests.
- E2E for risk/control/RCSA flow.

### 7.8 Dependencies

- Phase 0A, 0B, and 0C complete.

### 7.9 Completion Checklist

- Controls are platform objects.
- Risks link to controls only through relationship service.
- RCSA responses can attach evidence.
- Failed RCSA creates issue.
- Risk and control dashboards update from current state and events.

### 7.10 Acceptance Gate

Phase 1 is complete when a weak control identified through RCSA updates related risk exposure, creates an issue, emits events, and updates risk/control dashboards.

---

## 8. Phase 2 - Compliance Obligation Mapping

### 8.1 Scope

Build obligation library, obligation import, obligation-to-control mapping, mapping approval, compliance assessments, gaps, exceptions, waivers, remediation, and compliance dashboard.

### 8.2 Engineering Epics

1. **Obligation Library**
   - Implement obligation CRUD.
   - Support source name/type, requirement text, jurisdiction, regulatory domain, effective date, applicability, owner, evidence requirements, review frequency, and status.
   - Implement obligation import validation.

2. **Obligation-to-Control Mapping**
   - Use relationship service for mappings.
   - Add mapping approval workflow.
   - Support reject and remap flows.
   - Track mapped controls and policies.

3. **Compliance Assessments**
   - Implement assessment templates.
   - Implement assessment assignment and submission.
   - Support evidence sufficiency review.
   - Identify gaps based on responses and missing mappings.

4. **Gaps, Exceptions, and Waivers**
   - Implement compliance gap entity.
   - Convert gaps into issues and action plans.
   - Implement exception/waiver lifecycle for MVP.

5. **Compliance Dashboard**
   - Show obligation coverage, unmapped obligations, gaps, exceptions, and overdue remediation.

### 8.3 Required APIs

- `POST /obligations`
- `GET /obligations`
- `GET /obligations/{id}`
- `PATCH /obligations/{id}`
- `POST /imports/obligations`
- `POST /obligations/{id}/map-control`
- `POST /relationships/{id}/approve`
- `POST /compliance/assessments`
- `POST /compliance/assessments/{id}/submit`
- `POST /compliance/gaps`
- `POST /compliance/gaps/{id}/create-issue`
- `GET /dashboards/compliance`

### 8.4 Required Database Changes

- obligations.
- obligation imports.
- compliance assessments.
- compliance assessment responses.
- compliance gaps.
- exceptions.
- waivers.
- compliance dashboard projections.

### 8.5 Required Events

- ObligationCreated
- ObligationImported
- ObligationMappedToControl
- ObligationMappingApproved
- ObligationMappingRejected
- ComplianceAssessmentCreated
- ComplianceAssessmentSubmitted
- ComplianceGapIdentified
- ExceptionCreated
- WaiverCreated
- ActionPlanCreated

### 8.6 Required Frontend Surfaces

- Obligation library.
- Obligation detail page.
- Obligation import preview.
- Mapping approval task.
- Compliance assessment form.
- Gap list/detail.
- Compliance dashboard.

### 8.7 Required Tests

- Obligation CRUD tests.
- Import validation tests.
- Mapping approval tests.
- Gap detection tests.
- Gap-to-issue/action tests.
- Compliance dashboard projection tests.
- E2E for obligation gap remediation.

### 8.8 Dependencies

- Phase 1 controls.
- Phase 0 relationship, workflow, authorization, event, and evidence foundations.

### 8.9 Completion Checklist

- Obligations can be created and imported.
- Obligations map to shared controls through relationships.
- Mapping approval uses workflow service.
- Unmapped obligations can become gaps.
- Gaps create issues and action plans.
- Compliance dashboard updates.

### 8.10 Acceptance Gate

Phase 2 is complete when an unmapped obligation can be flagged as a compliance gap, converted into issue/action remediation, reflected on dashboards, and fully traced through events.

---

## 9. Phase 3 - Internal Audit Lifecycle

### 9.1 Scope

Build audit universe, planning, engagements, workprograms, test procedures, evidence requests, workpapers, review notes, findings, management responses, reports, remediation tracking, and audit dashboard.

### 9.2 Engineering Epics

1. **Audit Universe**
   - Implement auditable entities.
   - Link auditable entities to processes, risks, controls, business units, systems, obligations, prior findings, and open issues.
   - Support risk-based prioritization inputs.

2. **Audit Engagements**
   - Implement engagement CRUD.
   - Support scope, objectives, staffing, status, dates, and approval workflow.
   - Support workprogram creation.

3. **Test Procedures**
   - Implement test procedure CRUD.
   - Link tests to controls, risks, obligations, and evidence.
   - Support sample description, procedure description, requested evidence, result, conclusion, reviewer notes, and status.

4. **Evidence Requests and Workpapers**
   - Use workflow service for evidence requests.
   - Link reusable evidence to tests.
   - Support workpaper comments and review notes.

5. **Findings and Management Response**
   - Create findings from failed tests.
   - Link findings to risks, controls, obligations, evidence, and issues.
   - Capture management response and remediation ownership.

6. **Audit Dashboard and Reports**
   - Show engagement status, failed tests, findings by severity, overdue responses, and remediation aging.

### 9.3 Required APIs

- `POST /audit-universe`
- `GET /audit-universe`
- `POST /audit-engagements`
- `GET /audit-engagements`
- `GET /audit-engagements/{id}`
- `PATCH /audit-engagements/{id}`
- `POST /audit-engagements/{id}/approve`
- `POST /audit-tests`
- `POST /audit-tests/{id}/results`
- `POST /evidence-requests`
- `POST /findings`
- `POST /findings/{id}/management-response`
- `POST /findings/{id}/create-issue`
- `GET /dashboards/audit`

### 9.4 Required Database Changes

- audit universe entities.
- audit engagements.
- audit engagement staff.
- workprograms.
- test procedures.
- test results.
- evidence requests.
- workpapers.
- review notes.
- findings.
- management responses.
- audit dashboard projections.

### 9.5 Required Events

- AuditUniverseEntityCreated
- AuditEngagementCreated
- AuditEngagementApproved
- AuditTestCreated
- AuditTestPerformed
- AuditTestFailed
- EvidenceRequested
- EvidenceRequestCompleted
- FindingCreated
- ManagementResponseSubmitted
- FindingLinkedToIssue

### 9.6 Required Frontend Surfaces

- Audit universe list/detail.
- Audit engagement workspace.
- Workprogram/test procedure view.
- Evidence request panel.
- Workpaper/review notes panel.
- Finding list/detail.
- Management response task.
- Audit dashboard.

### 9.7 Required Tests

- Audit universe relationship tests.
- Engagement approval workflow tests.
- Test procedure execution tests.
- Evidence reuse tests.
- Failed test to finding tests.
- Finding to issue/action tests.
- Audit dashboard tests.
- E2E for failed audit test flow.

### 9.8 Dependencies

- Shared controls, risks, obligations, evidence, workflow, relationship, issue/action foundation.

### 9.9 Completion Checklist

- Audit universe links to shared objects.
- Audit tests use shared controls and evidence.
- Failed tests create findings.
- Findings create issues and action plans.
- Audit dashboard updates.

### 9.10 Acceptance Gate

Phase 3 is complete when a failed audit test on a shared control creates a finding, links to risk and obligation context, creates an issue/action plan, updates dashboards, and writes a complete audit trail.

---

## 10. Phase 4 - Integrated Platform Experience

### 10.1 Scope

Complete the shared user experience, search, task inbox, object detail shell, dashboards, import/export, notifications, and the Vendor Payment Management killer demo.

### 10.2 Engineering Epics

1. **Global Search**
   - Implement PostgreSQL full-text search.
   - Support filtering by object type, status, owner, business unit, severity, category, and date.
   - Apply authorization filtering.

2. **Task Inbox**
   - Show workflow tasks across Risk, Compliance, Audit, Evidence, Issues, and Actions.
   - Support filters by due date, status, object type, and priority.

3. **Object Detail Page Shell**
   - Standardize header, status, metadata, relationships, workflow, evidence, comments, timeline, related issues/actions, and audit trail link.

4. **Shared Components**
   - Relationship panel.
   - Evidence side panel.
   - Workflow status banner.
   - Timeline/activity feed.
   - Permission-aware action controls.
   - Impact analysis view.

5. **Executive Dashboard**
   - Show top risks, weak controls, compliance gaps, high-severity findings, overdue remediation, evidence health, and audit plan status.

6. **Import/Export**
   - Implement validation preview.
   - Implement duplicate detection.
   - Implement import history.
   - Implement export authorization and logging.

7. **Notifications**
   - Implement in-app notifications.
   - Implement email through Mailpit locally and production provider later.
   - Support task assigned, task due, overdue, approval requested, evidence requested/rejected, finding assigned, action overdue, issue closed, risk review due, and assessment launched.

8. **Vendor Payment Management Demo**
   - Implement repeatable demo seed/reset command.
   - Create the complete scenario dataset.
   - Add demo script and expected dashboard states.

### 10.3 Required APIs

- `GET /search`
- `GET /tasks`
- `GET /objects/{type}/{id}/timeline`
- `GET /objects/{type}/{id}/summary`
- `GET /dashboards/executive`
- `POST /imports/{type}`
- `GET /imports/{id}`
- `POST /exports/{type}`
- `GET /notifications`
- `POST /notifications/{id}/read`

### 10.4 Required Database Changes

- search projections.
- task inbox read model if needed.
- dashboard projections.
- imports.
- import rows/errors.
- exports.
- notifications.
- demo metadata if needed.

### 10.5 Required Events

- SearchProjectionUpdated
- DashboardProjectionUpdated
- ImportStarted
- ImportValidated
- ImportCompleted
- ImportFailed
- ExportPerformed
- NotificationCreated
- NotificationRead
- DemoDataLoaded

### 10.6 Required Frontend Surfaces

- Global search.
- Task inbox.
- Executive dashboard.
- Import preview and import history.
- Export action controls.
- Notification center.
- Complete Vendor Payment Management demo flow.

### 10.7 Required Tests

- Search permission filtering tests.
- Task inbox tests.
- Object detail shell integration tests.
- Import validation tests.
- Export authorization tests.
- Notification tests.
- Executive dashboard projection tests.
- Full Vendor Payment Management Playwright E2E test.

### 10.8 Dependencies

- Phases 0A through 3.

### 10.9 Completion Checklist

- Shared UX patterns are used across major objects.
- Search is permission-aware.
- Imports validate before commit.
- Exports are logged and authorized.
- Notifications work for workflow and evidence events.
- Demo reset command creates the complete scenario.

### 10.10 Acceptance Gate

Phase 4 is complete when the Vendor Payment Management killer demo works end to end across Risk, Compliance, Audit, Evidence, Issues, Actions, Workflow, Events, Relationships, and Dashboards.

---

## 11. Phase 5 - Hardening and MVP Release

### 11.1 Scope

Harden security, performance, observability, deployment, backup/restore, operational runbooks, and MVP release readiness.

### 11.2 Engineering Epics

1. **Performance Baseline**
   - Measure standard page load under 3 seconds.
   - Measure dashboard load under 5 seconds.
   - Measure search under 3 seconds.
   - Measure impact analysis under 10 seconds.
   - Measure bulk import for thousands of rows.

2. **Security Review**
   - Review authentication.
   - Review RBAC/ABAC policies.
   - Review tenant isolation.
   - Review evidence access.
   - Review export logging.
   - Review admin actions.

3. **Tenant Isolation Validation**
   - Run cross-tenant API tests.
   - Run cross-tenant search tests.
   - Run cross-tenant export tests.
   - Run cross-tenant evidence tests.
   - Run RLS tests where enabled.

4. **Evidence Retention and Legal Hold**
   - Validate S3 Object Lock configuration.
   - Validate retention tags.
   - Validate legal hold behavior.
   - Validate version preservation.

5. **Observability**
   - Add structured logs.
   - Add metrics.
   - Add traces.
   - Add health endpoints.
   - Add dashboards for API, database, events, imports, authorization, and evidence.
   - Add alerts for latency, error rate, event lag, DB saturation, and authorization-denial spikes.

6. **Deployment Pipeline**
   - Build CI pipeline.
   - Build staging deployment.
   - Add smoke tests.
   - Add container security scans.
   - Add migration safety checks.

7. **Operational Runbooks**
   - Backup and restore.
   - Failed deployment rollback.
   - Evidence storage incident.
   - Event relay lag.
   - Tenant isolation incident.
   - Authorization policy mistake.

### 11.3 Required APIs

- `GET /health/live`
- `GET /health/ready`
- `GET /health/deep`
- `GET /metrics`
- Admin-only operational endpoints where needed for event replay and diagnostics.

### 11.4 Required Database Changes

- monitoring/support tables only if needed.
- event relay diagnostics.
- import/export operational metadata hardening.

### 11.5 Required Events

- DeploymentSmokeTestPassed where useful in staging logs.
- BackupCompleted if backup status is surfaced in app/admin tooling.
- OperationalAlertRaised if alerts are represented in product/admin views.

### 11.6 Required Frontend Surfaces

- Admin audit log view.
- Admin import/export history.
- Admin evidence access log.
- Basic system status view for non-production environments.

### 11.7 Required Tests

- Load tests.
- Security regression tests.
- Tenant isolation E2E tests.
- Evidence retention tests.
- Backup/restore dry run.
- Deployment smoke tests.
- Full MVP regression suite.

### 11.8 Dependencies

- Phases 0A through 4.

### 11.9 Completion Checklist

- All PRD MVP release criteria pass.
- All critical E2E tests pass.
- Performance baselines are documented.
- Security review issues are triaged.
- Observability dashboards exist.
- Staging environment supports demo and smoke tests.
- Backup/restore runbook is validated.

### 11.10 Acceptance Gate

Phase 5 is complete when all MVP release criteria from the PRD pass and the product can be demonstrated, tested, deployed, monitored, and recovered in a controlled staging environment.

---

## 12. MVP Release Criteria

MVP 1.0 cannot be released until:

1. Risk, Control, Compliance, Audit, Issue, Evidence, and Workflow objects are integrated.
2. A control can link to risks, obligations, audit tests, evidence, findings, and issues.
3. Failed control testing can create a finding and update dashboards.
4. Compliance gaps can create issues and action plans.
5. RCSA results can update risk exposure.
6. Evidence can be reused across modules.
7. Authorization is enforced across UI, API, exports, and evidence downloads.
8. Critical actions create events.
9. Dashboards show cross-module status.
10. The Vendor Payment Management killer demo works end to end.
11. OpenAPI contracts exist for all MVP APIs and contract tests pass.
12. Cross-module integration tests prove control failure impact across Risk, Compliance, Audit, Issues, Events, and Dashboards.
13. Evidence upload, reuse, download authorization, versioning, and access logging are tested end to end.
14. Tenant isolation and ABAC denial scenarios are tested end to end.
15. The local demo stack can be started and seeded with one documented command.

---

## 13. Required Acceptance Tests

### 13.1 Failed Control Updates Risk and Compliance

Given a control is linked to a risk and an obligation, when an audit test marks the control ineffective, then:

- Finding is created.
- Control effectiveness changes.
- Related risk exposure is flagged.
- Related obligation status is flagged.
- Issue is created.
- Action plan can be assigned.
- Dashboards update.
- Events are written.
- Audit trail shows the sequence.

### 13.2 Compliance Gap Creates Remediation

Given an obligation has no mapped control, when a compliance officer marks it as requiring coverage, then:

- Compliance gap is created.
- Issue is opened.
- Action plan is assigned.
- Dashboards update.
- Events are written.

### 13.3 Evidence Reuse

Given evidence is uploaded for a control, when an auditor tests the same control, then:

- Auditor can view permitted evidence.
- Auditor can link the same evidence to the test.
- Evidence reuse is logged.
- Download authorization is checked.

### 13.4 ABAC Restriction

Given an auditor is assigned to Region A, when the auditor attempts to view a finding from Region B, then:

- Access is denied unless cross-region permission exists.
- Denial is logged.
- Object existence is not leaked where policy forbids visibility.

### 13.5 Tenant Isolation

Given two tenants exist, when a user from Tenant A queries APIs, search, exports, reports, events, or evidence, then:

- Tenant B records are never returned.
- Attempted cross-tenant access is denied and logged.

### 13.6 Control Import Validation

Given a user uploads a CSV of controls, when validation runs, then:

- Invalid rows are shown before commit.
- Duplicate candidates are flagged.
- Valid rows can be imported.
- Import events are written.
- Import history is queryable.

### 13.7 Event Outbox Reliability

Given a business action changes a control effectiveness rating, when the database transaction commits, then:

- Operational change and event/outbox record commit together.
- Projection handlers eventually update.
- Handler retries are idempotent.
- No duplicate side effects occur.

### 13.8 Vendor Payment Management Demo

The MVP demo must support:

1. Create process: Vendor Payment Management.
2. Create risk: Duplicate or fraudulent vendor payments.
3. Link controls: duplicate invoice detection, segregation of duties review, payment approval threshold.
4. Map obligations: anti-fraud policy requirement, internal financial control requirement, procurement policy requirement, regulatory reporting requirement.
5. Launch RCSA.
6. Business owner rates duplicate invoice detection as partially effective.
7. Residual risk increases.
8. Audit plan recommends Vendor Payment Controls Review.
9. Auditor tests the control.
10. Failed test creates a finding.
11. Finding creates an issue and action plan.
12. Executive dashboard updates automatically.
13. Event ledger shows the full sequence.
14. Permissions vary by persona.

---

## 14. Cross-Phase Dependencies

| Dependency | Required Before |
|---|---|
| Tenant and identity foundation | Any protected domain API |
| Authorization middleware | Any user-facing object mutation |
| Event/outbox foundation | Any material business workflow |
| Entity registry | Relationships, workflow tasks, evidence links, audit timeline |
| Relationship service | Control-risk, control-obligation, audit scope, findings |
| Workflow service | Approvals, evidence requests, issue closure, remediation |
| Evidence service | RCSA, compliance assessment, audit testing, issue closure |
| Issue/action foundation | Failed RCSA, compliance gaps, audit findings |
| Dashboard projections | Phase 1+ acceptance gates |

---

## 15. Extraction Path Triggers

### 15.1 OPA or SpiceDB

Extract embedded authorization when:

- Policy count or complexity becomes difficult to manage in application code.
- Independent policy deployment is required.
- Relationship-based authorization becomes dominant.
- Enterprise customer requires dedicated policy-as-code controls.

### 15.2 Kafka-Compatible Event Bus

Introduce Kafka or equivalent when:

- Event volume exceeds reliable PostgreSQL outbox polling capacity.
- External event subscriptions are required.
- Multiple independent projections need replay at scale.
- Real-time integrations or continuous monitoring require durable streaming.

### 15.3 Dedicated Graph Store

Introduce Neo4j, Amazon Neptune, or equivalent when:

- Impact analysis regularly exceeds 10 seconds.
- Interactive multi-hop graph visualization is required at enterprise scale.
- Graph algorithms are needed for recommendations or advanced analytics.

### 15.4 OpenSearch or Elasticsearch

Introduce dedicated search when:

- PostgreSQL search exceeds 3-second response target.
- Advanced ranking, faceting, highlighting, or analyzers are required.
- Search volume affects operational database performance.

### 15.5 EKS

Move to EKS when:

- Service count and scaling requirements exceed ECS/Fargate or simple container deployment comfort.
- Independent service scaling is required.
- Advanced networking, service mesh, or Kubernetes-native operations become necessary.

---

## 16. Implementation Governance

### 16.1 ADRs Required Before Production Build

Create ADRs for:

1. PostgreSQL operational store and relationship table.
2. Embedded MVP authorization and OPA/SpiceDB extraction path.
3. Transactional outbox and Kafka extraction path.
4. OpenAPI-first REST strategy.
5. Multi-tenancy, RLS, and single-tenant migration path.
6. Evidence storage with MinIO/S3 Object Lock.
7. Frontend architecture and shared component strategy.
8. Deployment path: ECS/Fargate or EC2 first, EKS later.
9. Search strategy: PostgreSQL first, OpenSearch later.

### 16.2 Definition of Done for Every Epic

An epic is complete only when:

- OpenAPI contracts are updated.
- Database migrations are included.
- Authorization rules are implemented.
- Events are emitted for material actions.
- Audit trail behavior is tested.
- Tenant isolation is tested where relevant.
- Frontend uses shared components where applicable.
- Unit/integration tests pass.
- Documentation is updated.
- Seed or demo data is updated if the feature affects demos.

### 16.3 Definition of Done for Every Phase

A phase is complete only when:

- All epics in the phase are complete.
- Acceptance gate passes.
- Phase-level E2E tests pass.
- Known defects are triaged.
- Performance impact is measured for core flows.
- Security-sensitive changes are reviewed.

---

## 17. Risks and Mitigations

| Risk | Mitigation |
|---|---|
| Platform becomes separate modules | Enforce shared controls, relationships, evidence, workflow, issues, and events. |
| Kernel overbuilt before demo value | Deliver vertical slices with working demo increments. |
| Authorization becomes inconsistent | Central middleware, shared policy helpers, policy decision logs, and ABAC tests. |
| Tenant isolation leaks | Tenant-scoped repositories, RLS where practical, cross-tenant E2E tests. |
| Event/audit gaps | Transactional outbox required for material actions. |
| Graph complexity arrives early | PostgreSQL relationship traversal first, graph projection later. |
| Evidence model is weak | Metadata/file separation, versioning, checksums, short-lived URLs, access logging, retention. |
| Business owners reject workflows | Task inbox, simple forms, workflow banners, and user testing during Phase 1. |
| Demo takes too long to prepare | Seed/demo reset command and scripted Vendor Payment flow. |
| API/frontend drift | OpenAPI-first contracts, generated clients, contract tests. |

---

## 18. Initial 12-Week Delivery Sequence

| Week | Theme | Primary Outcome |
|---|---|---|
| 1-2 | Skeleton and Contracts | Monorepo, CI, OpenAPI, local stack, tenant/user/role/taxonomy/entity foundations. |
| 3-4 | Trust and Relationships | Authorization, tenant isolation, outbox/events, audit trail, relationship service. |
| 5-6 | Control and Risk | Control library, risk register, scoring, control-risk relationships, basic dashboards. |
| 7-8 | RCSA and Compliance | RCSA flow, obligation library, control mapping, gap detection, issue/action creation. |
| 9-10 | Audit Lifecycle | Audit universe, engagements, tests, evidence requests, findings, management responses. |
| 11-12 | Integration and Demo | Search, task inbox, dashboards, imports, notifications, Vendor Payment demo, hardening pass. |

This sequence is an MVP execution guide. If delivery slips, cut breadth inside modules before cutting shared integration primitives.

