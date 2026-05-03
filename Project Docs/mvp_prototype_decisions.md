# NexusGRC MVP Prototype Decisions

This prototype implements the first working Vendor Payment Management vertical slice from `full_implementation_plan.md`.

## Decisions

- Use one modular Go API for the first backend instead of splitting deployable services immediately.
- Use PostgreSQL as operational store, relationship traversal store, and event/outbox store for the prototype.
- Use embedded RBAC/ABAC checks in the API for persona, tenant, role, assignment, region, and sensitivity decisions.
- Keep OPA/SpiceDB, Kafka, graph database, OpenSearch, and EKS as extraction paths rather than prototype dependencies.
- Build a functional React/Vite workspace as the first screen: dashboard, tasks, shared control detail, relationship impact, evidence, audit testing, issues/actions, and event ledger.

## Implemented Demo Flow

1. Control owner submits the duplicate invoice RCSA.
2. Duplicate invoice control becomes partially effective.
3. Related risk moves above appetite and mapped obligations become at risk.
4. Auditor reuses the existing control evidence for audit testing.
5. Auditor fails the audit test.
6. The platform creates a finding, issue, action plan, relationships, tasks, and events.
7. The dashboard, impact panel, and event ledger update from the same shared object model.

## Prototype Boundaries

- Local JWT/SSO/MFA is not implemented; persona headers provide local authenticated context.
- MinIO is included in Docker Compose, while evidence file upload/download is represented through metadata and reuse links.
- The API applies schema and demo data automatically for fast local startup; a production migration runner remains future work.
- Advanced imports, exports, notifications, graph visualization, and production observability are outside this first prototype slice.

