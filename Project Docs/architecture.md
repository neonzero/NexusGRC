---
name: architecture
description: Architecture decisions for Unified GRC Platform
version: 1.1.0
updated: 2026-05-02
project_name: Unified GRC Platform
communication_language: en
document_output_language: en
inputDocuments:
  - Project Docs/unified_grc_PRD.md
  - Project Docs/implementation_companion.md
---



# Architecture Decision Document

> **Note:** This document was generated via the BMAD Create Architecture workflow and subsequently refined to align with the Unified GRC PRD and Implementation Companion.
>
> _This document builds collaboratively through step-by-step discovery. Sections are appended as we work through each architectural decision together._

## Project Context Analysis

### Requirements Overview

**Functional Requirements:**
- Unified object model with Control as shared platform-level object
- Three core modules: Risk Management, Compliance Obligation Mapping, Internal Audit Lifecycle Management
- Shared platform kernel with: unified object model, shared control library, relationship graph layer, central workflow engine, RBAC+ABAC authorization, evidence repository, event-sourced audit ledger, API and event integration layer, dashboards and reporting
- End-to-end workflows from risk identification to compliance mapping, audit testing, finding creation, and remediation tracking
- Reusable evidence across audit, compliance, control testing, and assessments
- Centralized workflow for assignments, approvals, reviews, escalations, evidence requests, remediation, and reassessments
- Append-only event logging for all material business, workflow, access, integration, and security actions
- Permission-aware relationship visibility
- Temporal reporting capabilities (point-in-time queries)
- API-first approach with OpenAPI contracts
- Import/export capabilities
- Multi-tenant SaaS architecture

**Non-Functional Requirements:**
- Integration depth as primary market differentiator (not checklist breadth)
- Performance: Standard page load <3s, dashboard load <5s, search <3s, graph impact analysis <10s
- Scalability: Multi-tenant, thousands of users per tenant, tens of thousands of objects, millions of events
- Availability: MVP target 99.5%, enterprise target 99.9%+
- Security: SSO/MFA readiness, encryption in transit and at rest, tenant isolation, least privilege access
- Auditability: Native through event sourcing, immutable audit trails
- Compliance readiness: Architecture should support SOC 2, ISO 27001, data privacy requirements
- Observability: JSON structured logs, OpenTelemetry tracing, Prometheus metrics, health endpoints, alerting
- Development quality: Trunk-based development, CI/CD, testing, security scanning
- UX: Enterprise-grade but simple, relationship-aware, workflow-driven, persona-specific

**Scale & Complexity:**
- Primary domain: Full-stack enterprise SaaS platform (web/backend/database/event streaming)
- Complexity level: Enterprise/high (regulated multi-tenant GRC platform with complex relationships)
- Estimated architectural components: 12+ core services + shared kernel + frontend + infrastructure

### Technical Constraints & Dependencies
- Must support highly regulated enterprise customers (financial services, insurance, energy, critical infrastructure, public sector)
- Must prepare for future modules: Policy, Whistleblower, Investigations, TPRM, BCMS, ESG, AI Governance, Model Risk, Board Reporting
- Must avoid overbuilding MVP while preserving extraction paths for future scaling
- Should use PostgreSQL-first MVP architecture with explicit extraction paths
- Must support both cloud-portable deployment (AWS, Azure) and potential single-tenant/on-premise-style deployments
- Need for contract-first development with OpenAPI 3.1
- Requirement for tenant isolation at multiple layers (API, service, policy, database, event, storage, search, reporting)

### Cross-Cutting Concerns Identified
- **Auditability & Compliance**: Event sourcing, immutable logs, access controls, reporting
- **Security & Authorization**: RBAC + ABAC, tenant isolation, least privilege, secure defaults
- **Data Consistency & Integrity**: Shared objects, relationship management, transactional outbox pattern
- **Performance & Scalability**: Caching strategies, database indexing, event processing, horizontal scaling
- **Observability & Operability**: Logging, tracing, metrics, health checks, alerting
- **Extensibility & Future-Proofing**: Modular design, clear contracts, extraction paths, plugin architectures
- **User Experience & Workflow**: Consistent UI components, workflow-driven UX, persona-specific views

### Regulatory & Compliance Requirements
- Must support financial services, insurance, energy/utilities, critical infrastructure, public sector
- Architecture should support SOC 2, ISO 27001, data privacy requirements (GDPR, PDPL, etc.)
- Evidence management must support legal hold, retention policies, tamper-resistance
- Access controls must support segregation of duties, regional restrictions, role-based limitations
- Audit trails must be reconstructable, queryable, and exportable with proper authorization

**Project Complexity Assessment: ENTERPRISE LEVEL**
This is a complex, regulated enterprise platform requiring careful attention to auditability, security, scalability, and integration depth rather than feature breadth.

## Starter Template Evaluation

### Primary Technology Domain

Full-stack enterprise SaaS platform based on project requirements analysis

### Starter Options Considered

Evaluated options for enterprise full-stack Go/React/PostgreSQL platforms:
1. Custom Monorepo with Docker Compose (most aligned with documented architecture)
2. T3 Stack-inspired (adapted for Go backend - excellent DX but needs backend work)
3. Enterprise Go Microkit (backend-focused, needs significant frontend setup)
4. Full Custom Architecture (perfect alignment but more initial setup)

### Selected Starter: Custom Monorepo with Docker Compose

**Rationale for Selection:**
1. Best Alignment: Matches the documented technical architecture
2. Technology Fit: Supports Go backend + Node.js/TypeScript BFF + React frontend
3. Extensibility: Clear paths to add specialized stores (graph, event, search)
4. Team Experience: Matches modern full-stack development practices
5. Deployment Ready: Docker-compose foundation for local dev and cloud deployment
6. API-First: Natural fit for OpenAPI-driven development
7. Observability: Easy to add logging, tracing, metrics from start

**Initialization Command:**

```bash
# Create monorepo structure
mkdir -p unified-grc-platform/{frontend,backend,api-gateway,shared,infra,docs}
cd unified-grc-platform

# Initialize frontend
cd frontend
npm create vite@latest . -- --template react-ts
npm install @tanstack/react-query zustand tailwindcss postcss autoprefixer
npx tailwindcss init -p
cd ..

# Initialize backend Go modules
cd backend
go mod init github.com/neonzero/unified-grc-platform/backend
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
cd ..

# Initialize api-gateway
cd api-gateway
npm init -y
npm install express typescript @types/node @types/express
npx tsc --init
cd ..

# Initialize shared types
cd shared
npm init -y
npm install typescript
npx tsc --init
cd ..

# Setup docker-compose
cd infra
# Create docker-compose.yml with services for:
# - postgres
# - minio (s3 compatible)
# - redis (caching)
# - Each Go service
# - Node.js API gateway
# - Frontend dev server
cd ..

# Initialize git repo
git init
echo 'node_modules/' >> .gitignore
echo '__pycache__/' >> .gitignore
echo '*.log' >> .gitignore
echo '.env' >> .gitignore
git add .
git commit -m 'Initial monorepo structure for Unified GRC Platform'
```

**Architectural Decisions Provided by Starter:**

**Language & Runtime:**
- Frontend: React 18 + TypeScript (Vite)
- Backend Services: Go 1.22+ (standard library focused)
- API Gateway: Node.js 20+ + TypeScript
- Shared: TypeScript for contracts and types

**Styling Solution:**
- Tailwind CSS for utility-first styling
- PostCSS for processing
- Responsive design foundation

**Build Tooling:**
- Vite for frontend development/build
- Go build tool for backend services
- tsc for TypeScript compilation
- Docker-compose for container orchestration
- Makefile or npm scripts for task automation

**Testing Framework:**
- Frontend: Vitest + React Testing Library
- Backend: Go testing + testify
- Contract: Pact or custom OpenAPI validation
- E2E: Playwright or Cypress
- Load: k6 or similar

**Code Organization:**
- Monorepo with clear service boundaries
- Domain-driven organization within services
- Shared contracts and types in /shared
- Infrastructure as Code in /infra
- Documentation in /docs

**Development Experience:**
- Docker-compose dev: one-command local stack
- Hot reloading for frontend (Vite)
- Go compile on save (using air or similar)
- TypeScript type checking
- API client generation from OpenAPI specs
- Swagger UI for API documentation
- Pre-commit hooks for linting/formatting

**Note:** Project initialization using this approach should be the first implementation story, followed by setting up the shared kernel services as defined in the technical architecture.

## 3. Deployment Strategy Decision
**Decision**: Blue/Green Deployments with Database Migration Strategy
- Two identical environments (blue/green) behind load balancer
- Switch traffic after successful deployment and health checks
- Handle database migrations carefully (backward compatible, then cleanup)
- Instant rollback capability if issues detected
- Consider feature flags for finer-grained control within environments


## Data Architecture Decisions

### 1. Primary Database Choice
**Decision**: PostgreSQL 15+ as primary database with extraction paths
- Selected for proven reliability, ACID compliance, rich feature set, and strong ecosystem
- Extraction paths planned for specialized stores (Neo4j for graph relationships, EventStoreDB for event sourcing, OpenSearch for search)
- Use connection pooling and read replicas for scalability

### 2. Data Modeling Approach
**Decision**: Domain-Driven Design approach for data modeling
- Bounded contexts for Risk, Compliance, Audit, and shared kernel
- Entities, value objects, and aggregates designed for business clarity
- Anti-corruption layers between bounded contexts where needed

### 3. Data Validation Strategy
**Decision**: Hybrid validation strategy (DB constraints + domain + application)
- Database-level: NOT NULL, UNIQUE, CHECK constraints, foreign keys
- Domain-level: Business rule validation in domain services
- Application-level: Input validation at API boundaries
- This layered approach ensures data integrity at multiple levels

### 4. Migration Approach
**Decision**: golang-migrate for database migrations
- Go-based, simple, reliable
- Supports both up and down migrations
- Easy to integrate into CI/CD pipeline

### 5. Caching Strategy
**Decision**: Redis for distributed caching (with application-level caching for hot data)
- Distributed cache for shared data across service instances
- Application-level caching (e.g., sync.Map or lru-cache) for very hot, service-specific data
- Cache warming strategies for predictable workloads
- TTL policies based on data volatility

## Authentication & Security Decisions

### 1. Authentication Method
**Decision**: JWT-based local authentication for MVP, with SSO/SAML/OIDC architecture prepared for post-MVP
- MVP: Username/password or email-based JWT authentication with bcrypt-hashed passwords
- Post-MVP: SAML/OIDC integration for enterprise identity providers (Azure AD, Okta, PingIdentity, etc.)
- MFA readiness: Database schema and auth middleware designed to accommodate MFA enrollment and verification flows
- Reduces password fatigue and improves security posture when SSO is activated

### 2. Authorization Patterns
**Decision**: Embedded authorization using Casbin or Oso for MVP, with a migration path to SpiceDB or OPA when policy scale demands a dedicated service
- Casbin or Oso are embeddable in Go/Node.js and store policies in PostgreSQL, avoiding separate infrastructure in Week 1-2
- Supports RBAC for coarse permissions and ABAC for object-level checks (ownership, assignment, region, sensitivity)
- Policy as code with version control and testing
- Migration path: Extract to SpiceDB (relationship-based permissions) or OPA (policy-as-code) when tenant count, policy complexity, or independent policy operations require a dedicated authorization service

### 3. Security Middleware & Practices
**Decision**: Comprehensive Security Framework approach
- Implement OWASP Top 10 protections
- Input validation and output encoding
- Secure headers and CSP
- CSRF protection where applicable
- Regular security scanning and penetration testing

### 4. Data Encryption Approach
**Decision**: Hybrid Approach
- Application-level encryption for PII, credentials, and sensitive fields
- Database-level encryption (e.g., TDE or column-level) for general data-at-rest
- Use industry-standard algorithms (AES-256-GCM)
- Proper key management (e.g., HashiCorp Vault, AWS KMS, or cloud provider KMS)

## API & Communication Decisions

### 1. API Design Patterns
**Decision**: RESTful APIs with OpenAPI 3.1
- Matches the documented architecture
- Better for enterprise integrations, bulk import/export, and external analytics tools
- Strong ecosystem for documentation, testing, and mocking
- Can consider GraphQL later for specific UI needs if beneficial

### 2. API Documentation Approach
**Decision**: OpenAPI 3.1 as Source of Truth
- Write specs before implementation
- Generate TypeScript clients for frontend
- Generate Go server stubs where practical
- Use mock servers for frontend development
- Run contract tests in CI to prevent drift

### 3. Error Handling Standards
**Decision**: RFC 7807 Problem Details for HTTP APIs
- Standardized format that clients can rely on
- Includes support for error extensions and localization
- Well-supported in libraries and frameworks

### 4. Rate Limiting Strategy
**Decision**: Hybrid Approach
- Global rate limits at API gateway (e.g., 1000 requests/hour per tenant)
- Service-specific limits for expensive operations (e.g., bulk imports, complex reports)
- Use standardized headers (Retry-After, X-RateLimit-Limit, etc.)

### 5. Service Communication Patterns
**Decision**: Hybrid Approach
- Synchronous HTTP/REST for direct service requests (CRUD operations)
- Asynchronous for MVP: In-process handlers + PostgreSQL-backed async workers using the transactional outbox pattern
  - Event publishing (business events, workflow events)
  - Notifications (email, in-app)
  - Data projections (search, reporting)
  - Cross-service updates that don't require immediate response
- Extraction path: Introduce a Kafka-compatible event bus when real-time streaming, high-throughput projections, or external integrations justify the operational complexity

## Infrastructure & Deployment Decisions

### 1. Hosting Strategy
**Decision**: Hybrid Approach
- Managed services: Amazon RDS (PostgreSQL), S3 (storage)
- Self-managed: Application services (Go backend, Node.js gateway) on ECS/Fargate or EC2 for MVP; EKS when multi-service orchestration and auto-scaling justify Kubernetes complexity
- This matches the technical architecture and provides operational simplicity
  for complex infrastructure while maintaining control over application logic

### 2. CI/CD Pipeline Approach
**Decision**: GitHub Actions with reusable workflows
- Tight GitHub integration for PR triggers, environment protection
- Reusable workflows for common patterns (build, test, deploy)
- Good support for matrix testing and deployment strategies
- Extensive marketplace for actions (security scanning, notifications, etc.)

## Monitoring & Observability Decisions

### 1. Monitoring Approach
**Decision**: Comprehensive Observability
- Infrastructure metrics (Prometheus + Node Exporter)
- Application metrics (Prometheus client libraries)
- Structured logging (ELK stack or Loki)
- Distributed tracing (Jaeger or Tempo)
- Health checks and synthetic monitoring
- Alerting (Alertmanager or similar)

### 2. Logging Strategy
**Decision**: Structured Logging with Correlation IDs
- JSON format with timestamp, level, message, service, trace_id, span_id
- Include relevant context (user_id, tenant_id, operation)
- Propagate trace IDs across service boundaries
- Use correlation IDs for requests that span multiple services

### 3. Tracing Strategy
**Decision**: Comprehensive Distributed Tracing
- Instrument all service boundaries (HTTP, database, cache, messaging)
- Trace database queries, cache operations, external API calls, and background job execution
- Use context propagation for async operations (event relay workers, background jobs)
- Sample at 100% for critical paths, lower sampling for high-volume ops



## Missing Specifics Addressed (per Review Notes)

### ULID Strategy
**Decision**: Use ULIDs (Universally Unique Lexicographically Sortable Identifier) for all entity IDs
- Provides sortable UUIDs that are more efficient than UUIDv4 for database indexing
- 128-bit compatibility with UUID format
- Generated consistently across all services
- Libraries: github.com/oklog/ulid (Go) or ulid.js (JavaScript/TypeScript)

### PostgreSQL Row-Level Security (RLS)
**Decision**: Implement RLS for tenant isolation at the database level
- Complements application-level tenant isolation
- Provides defense-in-depth for multi-tenant security
- Policies defined per tenant_id in JWT claims
- Applied to all tables containing tenant-specific data

### Unified Relationships Table
**Decision**: Centralized `relationships` table to manage object-to-object connections
- Schema: `(id ULID, source_id ULID, target_id ULID, relationship_type VARCHAR, metadata JSONB, created_at TIMESTAMP, updated_at TIMESTAMP)`
- Indexes on `(source_id, relationship_type)` and `(target_id, relationship_type)` for efficient traversal
- Enables complex graph queries while maintaining relational integrity
- Soft-delete support via `deleted_at` timestamp

### Transactional Outbox Pattern
**Decision**: Use transactional outbox for reliable event publishing
- Ensures atomicity between state changes and event publication
- Events stored in `outbox_events` table within same transaction as business logic
- Separate publisher service reads from outbox and sends to message broker
- Guarantees at-least-once delivery with deduplication downstream

### Event Table Schema
**Decision**: Standardized event sourcing table structure
- Table: `event_store` with columns: `(id ULID, aggregate_type VARCHAR, aggregate_id ULID, event_type VARCHAR, event_data JSONB, metadata JSONB, occurred_at TIMESTAMP, recorded_at TIMESTAMP)`
- Indexes on `(aggregate_type, aggregate_id, occurred_at)` for stream reconstruction
- Append-only design with immutable records
- Supports both business events and system/audit events

### Evidence Presigned URL Flow
**Decision**: Time-limited presigned URLs for secure evidence access
- Evidence stored in MinIO/S3 with bucket-level encryption
- Access via time-limited presigned URLs (e.g., 15 minutes)
- URLs generated on-demand with proper authorization checks
- Supports both upload and download operations
- Audit logging of all presigned URL generation and usage

### Server-Sent Events (SSE) for Real-Time Updates
**Decision**: SSE endpoint for real-time UI updates where appropriate
- Lightweight alternative to WebSockets for server-to-client streaming
- Automatic reconnection handling in clients
- Used for: workflow status updates, notification streams, live dashboard metrics
- Falls back to polling for environments where SSE is not supported
- Integration with authentication via JWT in headers

### Concrete Feature Flags Approach
**Decision**: Environment-variable-based feature flags for MVP
- Simple on/off toggles via environment variables (e.g., `ENABLE_ADVANCED_ANALYTICS=true`)
- Checked at application startup and exposed via a lightweight config package
- No external infrastructure or service dependencies
- Post-MVP extraction path: LaunchDarkly, Unleash, or similar when granular (user-level, tenant-level, percentage-based) rollouts are required

### 12-Week Vertical Slice Roadmap
**Decision**: Vertical slices that prove the integrated operating model before adding breadth
- Week 1-2: Skeleton and Contracts — Monorepo, CI/CD, OpenAPI specs, local Docker Compose stack, seed data framework
- Week 3-4: Control Plane — Control CRUD, lifecycle, effectiveness, unified relationship storage, control-to-risk linking, control-to-obligation mapping, basic authorization checks
- Week 5-6: Risk and RCSA — Risk register, scoring, RCSA template/submission, issue creation from failed RCSA, risk dashboard
- Week 7-8: Compliance and Gaps — Obligation library, obligation-to-control mapping approval, compliance assessment, gap detection, gap-to-issue creation
- Week 9-10: Audit Lifecycle — Audit universe, engagement creation, test procedures, findings, finding-to-issue creation, audit dashboard
- Week 11-12: Integration and Demo — Cross-module dashboards, event ledger visibility, killer demo data, end-to-end tests, performance baseline
- Key principle: Build one complete cross-module user journey end to end before adding breadth

### Makefile / CLI Commands
**Decision**: Standardized development workflow via Makefile
- Targets: `make dev` (local stack), `make test` (unit tests), `make build` (binaries)
- `make migrate-up/down` for database migrations
- `make generate` for code generation (sqlc, OpenAPI clients)
- `make lint` and `make fmt` for code quality
- `make docker-build` and `make docker-compose-up` for container workflows

### Concrete DB Indexes
**Decision**: Strategic indexing for query performance
- ULID primary keys (automatically indexed)
- Foreign key indexes on all relationship columns
- Composite indexes for common query patterns:
  - `(tenant_id, created_at)` for temporal queries
  - `(status, tenant_id)` for filtering dashboards
  - `(object_type, tenant_id)` for object listings
  - Specific indexes for search fields as needed
- Regular index usage monitoring via `pg_stat_user_indexes`

### Frontend Monorepo Packages
**Decision**: Clearly delineated frontend packages in `/frontend/packages`
- `@platform/ui`: Shared React components (buttons, forms, modals, tables)
- `@platform/hooks`: Custom React hooks for data fetching, auth, etc.
- `@platform/utils`: Utility functions (date formatting, validation helpers)
- `@platform/config`: Runtime configuration and constants
- `@platform/api`: Generated API clients from OpenAPI specs
- Each package with independent versioning where beneficial

### Contract Test Tools
**Decision**: Use Schemathesis and Dredd for contract validation
- Schemathesis: Property-based testing for OpenAPI 3.1 APIs
- Dredd: HTTP API validation framework for endpoint-by-endpoint validation
- Integrated into CI pipeline to prevent contract drift
- Mock server generation for frontend development independence
- Contract tests run against both stubbed and real implementations

### E2E Tool
**Decision**: Playwright for end-to-end testing
- Chosen for reliability, auto-waiting, and tracing capabilities
- Tests structured by user journey: risk assessor, auditor, compliance officer
- Parallel test execution for faster feedback
- Integration with CI pipeline for pre-merge validation
- Visual testing for critical UI components where appropriate

### Code Generation Tools
**Decision**: Automated generation for boilerplate and contracts
- sqlc: Type-safe Go code from SQL queries
- openapi-generator: TypeScript clients from OpenAPI 3.1 specs
- protoc: Go code from protobuf definitions (if using gRPC internally)
- go:generate directives for seamless integration
- Template customization for project-specific conventions
## Summary

This architecture document captures the key decisions for the Unified GRC Platform based on:
1. Project Requirements Document (PRD)
2. Platform Kernel Technical Architecture
3. BMAD architecture workflow
4. Internal audit perspective for compliance and governance requirements

The architecture is designed to be:
- **Auditability-first**: Native event sourcing, immutable logs, comprehensive traceability
- **Secure-by-design**: Defense in depth, zero trust principles, compliance-ready
- **Scalable**: Horizontal scaling, caching strategies, extraction paths for specialized stores
- **Maintainable**: Clear boundaries, contract-first development, observability
- **Enterprise-ready**: Multi-tenancy, high availability, disaster recovery prepared

Next steps would involve creating detailed service contracts, implementing core shared kernel services, and beginning vertical slice development for risk management module.
