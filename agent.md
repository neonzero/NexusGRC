# Agent Guidance

This repository is for the Unified GRC Platform described in [Project Docs/unified_grc_PRD.md](Project%20Docs/unified_grc_PRD.md). Use that PRD as the product source of truth.

## Product Intent

Build an enterprise governance, risk, compliance, audit, and operational resilience platform. The main objective is to become the most integrated GRC solution in the market. The MVP is not three separate tools or a loose feature collection; it is one connected GRC control plane for:

- Risk Management and RCSA
- Compliance Obligation Mapping
- Internal Audit Lifecycle Management

The defining architecture decision is that `Control` is a shared platform-level object. Do not duplicate controls inside risk, compliance, or audit modules.

Integration depth is the product differentiator. Every implementation choice should strengthen shared objects, shared workflows, shared evidence, shared authorization, shared events, shared analytics, or cross-module impact propagation.

## Non-Negotiable Platform Invariants

- Shared objects are preferred over module-local copies.
- Integration before breadth: prove cross-module journeys before filling out isolated module features.
- `Control`, `Evidence`, `Issue`, `Action Plan`, `Workflow`, `Event`, and relationships are platform primitives.
- Relationships are first-class records with metadata, status, approval history, effective dates, evidence references, and tenant scope.
- Evidence is uploaded once and reused across controls, test procedures, obligations, findings, and issues.
- Workflow is centralized for assignments, approvals, reviews, escalations, evidence requests, remediation, and reassessments.
- Every material business, workflow, access, integration, and security action emits an append-only event.
- Authorization must combine RBAC with ABAC/contextual checks and must be enforced consistently in UI, API, exports, and evidence downloads.
- Relationship visibility must be permission-aware.
- Designs must support temporal questions and point-in-time reporting.
- MVP architecture must leave room for Policy, Whistleblower, Investigations, TPRM, BCMS, ESG, AI Governance, Model Risk, and Board Reporting without overbuilding those modules now.

## MVP Scope

MVP 1.0 must include:

- Platform kernel
- Tenant, user, role, organization unit, process, taxonomy, and object registry foundations
- Risk register and RCSA
- Shared control library
- Obligation library and obligation-to-control mapping
- Compliance assessments, gaps, exceptions, and remediation
- Audit universe, audit planning, engagements, workprograms, test procedures, workpapers, findings, management responses, and reports
- Issue and action tracking
- Evidence repository
- Workflow engine
- Dashboards and reporting
- Import/export
- API foundation
- Event-sourced audit ledger
- RBAC plus ABAC authorization foundation
- Entity relationship graph foundation

Do not implement full ESG, TPRM, BCMS, whistleblower, investigation, AI governance, model risk, regulatory change, or board portal functionality in MVP 1.0 unless explicitly requested.

## Core Domain Model

Core objects:

- Tenant
- User
- Role
- Organization Unit
- Process
- Risk
- Control
- Obligation
- Policy
- Assessment
- RCSA
- Audit Universe Entity
- Audit Engagement
- Test Procedure
- Evidence
- Finding
- Issue
- Action Plan
- Workflow Instance
- Task
- Comment
- Event
- Taxonomy Term

Required relationships:

- Organization Unit owns Process
- Process has Risk
- Risk is mitigated by Control
- Control satisfies Obligation
- Policy implements Obligation
- Control is tested by Test Procedure
- Audit Engagement covers Audit Universe Entity
- Audit Engagement tests Control
- Test Procedure produces Finding
- Finding relates to Risk, Control, and Obligation
- Finding creates Issue
- Issue is remediated by Action Plan
- Evidence supports Control, Test Procedure, Obligation, Finding, or Issue
- User owns Risk, Control, Issue, or Action Plan

## Control Requirements

Controls must support:

- ID, title, description, owner, business unit, process, type, frequency, classification, status
- Preventive/detective/corrective classification
- Manual/automated classification
- Key/non-key classification
- Related risks, obligations, policies, test procedures, evidence
- Effectiveness rating
- Last tested date and next review date

Control lifecycle:

- Draft
- Submitted
- Approved
- Active
- Under Review
- Retired
- Archived

Effectiveness ratings:

- Effective
- Mostly effective
- Partially effective
- Ineffective
- Not tested
- Not applicable

When control status or effectiveness changes, calculate and expose impacted risks, obligations, policies, audit tests, findings, issues, business units, processes, evidence, and dashboards.

## Architecture Direction

Follow the PRD's layered architecture:

- UI layer
- API gateway/BFF layer
- Authorization and policy layer
- Business services
- Workflow engine
- Event ledger and event bus
- Relationship graph layer
- Transactional data layer
- Evidence/document layer
- Reporting and analytics layer
- Integration layer

Recommended stack direction:

- AWS on EKS as the primary deployment target, with cloud portability in mind.
- PostgreSQL for current operational state.
- Neo4j or Amazon Neptune for relationship traversal and impact analysis.
- EventStoreDB or Kafka with an append-only event-store pattern for historical truth.
- S3 with Object Lock/WORM capability for evidence storage.
- SpiceDB or OPA for authorization policy decisions.
- Go or Java/Spring Boot for core services.
- Node.js/TypeScript or Go for API gateway/BFF.
- REST for stable enterprise APIs and bulk operations.
- GraphQL where useful for relationship-heavy UI queries.
- Kafka-compatible event bus for projections, notifications, analytics, and integrations.

Capture major architecture decisions as ADRs before locking implementation choices.

## Security And Auditability

Security must be treated as a product feature, not an implementation detail.

- Enforce tenant isolation.
- Support SSO and MFA readiness.
- Encrypt data in transit and at rest.
- Apply least-privilege access.
- Log evidence access, evidence downloads, exports, admin actions, authorization denials, workflow actions, and integration activity.
- Use append-only event history for material changes.
- Never expose evidence or relationship data without authorization checks.
- ABAC decisions should consider tenant, role, business unit, region, ownership, assignment, sensitivity, object status, workflow state, and action type.

## Workflow Expectations

MVP workflow templates should include:

- Risk review and approval
- RCSA assignment, review, and approval
- Control approval
- Obligation mapping approval
- Compliance assessment review
- Audit engagement approval
- Finding review
- Issue remediation
- Evidence request and approval

Workflow actions must create events and update task state consistently.

## API And Integration Expectations

Expose APIs for:

- Risks
- Controls
- Obligations
- Control mappings
- Audit engagements
- Findings
- Issues
- Action plans
- Evidence metadata
- Workflow tasks
- Events
- Import/export

Design APIs and event streams so analytics, continuous monitoring, exception imports, control test result imports, webhooks, and future KNIME/Alteryx integration can be added without reworking core models.

## UX Expectations

The UX should be enterprise-grade, relationship-aware, workflow-driven, and persona-specific.

Core patterns:

- Global search
- Object detail pages
- Relationship panels
- Timeline/activity feed
- Task inbox
- Dashboard drill-downs
- Evidence side panel
- Workflow status banner
- Impact analysis view
- Admin configuration screens

Every major object detail page should show title/status, metadata, owner/assignment, relationships, workflow status, evidence, comments, activity timeline, related issues/actions, and audit trail access.

Business-owner workflows should be simple, task-based, and low-friction.

## Acceptance Scenarios To Preserve

These scenarios should guide implementation and tests:

- A failed control test creates a finding, changes control effectiveness, flags related risk exposure, flags related obligation status, creates an issue, updates dashboards, and writes events.
- An obligation without mapped controls can become a compliance gap, open an issue, assign an action plan, update dashboards, and write events.
- Evidence uploaded for a control can be reused by an auditor with authorization checks and reuse logging.
- ABAC blocks access to restricted regional records and logs the denial.
- CSV control library import validates rows, reports errors before import, creates valid controls, and writes import events.

## Killer Demo

The MVP must support the Vendor Payment Management demo:

1. Create a process: Vendor Payment Management.
2. Create a risk: Duplicate or fraudulent vendor payments.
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

## Release Gates

Do not consider MVP 1.0 releasable until:

- Risk, Control, Compliance, Audit, Issue, Evidence, and Workflow objects are integrated.
- A control can link to risks, obligations, audit tests, evidence, findings, and issues.
- Failed control testing can create a finding and update dashboards.
- Compliance gaps can create issues and action plans.
- RCSA results can update risk exposure.
- Evidence can be reused across modules.
- Authorization is enforced across UI, API, exports, and evidence downloads.
- Critical actions create events.
- Dashboards show cross-module status.
- The Vendor Payment Management demo works end to end.

## Engineering Guidance

- Prefer explicit domain models and service boundaries over generic CRUD-only implementation.
- Keep shared platform services thin but correct before expanding module features.
- Avoid siloed module schemas that cannot express cross-module impact.
- Model IDs, tenant IDs, ownership, status, timestamps, and audit metadata consistently.
- Use structured imports/exports with validation and pre-import error reporting.
- Add tests around cross-module flows, authorization checks, event emission, and relationship updates.
- Keep dashboards backed by live projections from authoritative state, graph, and event sources.
- Favor boring, auditable enterprise behavior over clever shortcuts.
