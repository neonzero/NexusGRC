# Review Notes — architecture.md

**Reviewed against:** unified_grc_PRD.md + implementation_companion.md  
**Date:** 2026-05-02  
**Reviewer:** OpenCode

---

## Critical Inconsistencies

### 1. Authorization: Recommends OPA as a centralized service from Day 1
**architecture.md (line 270):** "Centralized Authorization Service with OPA"  
**PRD / Companion:** Casbin or Oso **embedded** for MVP, with an explicit migration path to SpiceDB/OPA later.

**Risk:** Running OPA as a separate centralized service adds sidecar/cluster operational complexity, networking, and deployment overhead in Week 1-2. This directly contradicts the "pragmatic foundations" and "PostgreSQL-first" principles. The PRD explicitly chose embedded authorization to avoid this.

**Fix:** Change to "Embedded authorization (Casbin or Oso) for MVP, migrating to OPA/SpiceDB when policy scale demands a dedicated service."

---

### 2. Service Communication: Lists Kafka in the initial architecture
**architecture.md (line 324):** "Asynchronous via Kafka/event bus"  
**PRD / Companion:** In-process pub/sub + async workers via PostgreSQL `LISTEN/NOTIFY` or polling for MVP. Kafka introduced only when "real-time streaming and external integrations require it."

**Risk:** This implies Kafka is part of the initial infrastructure, which means operating a message broker cluster before proving the product. The companion defers Kafka to post-MVP.

**Fix:** Remove Kafka from the MVP communication pattern. State: "In-process handlers + PostgreSQL-backed async workers for MVP; Kafka-compatible bus when throughput/integration volume justifies it."

---

### 3. Backend Tooling: Recommends a Go ORM (`go-prisma`)
**architecture.md (line 135):** `go get github.com/osgochina/dblayer/go-prisma`  
**Companion:** Recommends `sqlc` for type-safe generated code from SQL queries, explicitly favoring it over ORM for complex domain queries.

**Risk:** ORM abstraction will fight the complex JSONB, recursive CTE, and RLS patterns defined in the companion schema. `sqlc` is the documented choice.

**Fix:** Replace ORM reference with `sqlc`.

---

### 4. Authentication: Implies full SSO implementation
**architecture.md (line 264):** "Single Sign-On (SSO) with SAML/OIDC"  
**PRD:** "SSO readiness" and "MFA readiness" — architect for it, but don't overbuild.

**Risk:** Implementing SAML/OIDC identity provider integration is a large chunk of work that can delay the MVP. "Readiness" means the auth model can accommodate it later (e.g., store external IDP fields, JWT-based middleware).

**Fix:** Clarify: "Local JWT-based auth for MVP with SSO/SAML/OIDC integration architecture prepared for post-MVP."

---

## Duplicates & Cleanup

### 5. Deployment Strategy section appears twice
- Lines 218-224
- Lines 346-352 (exact duplicate)

Remove one instance.

---

### 6. Frontmatter contains auto-generated artifacts
Lines 1-18 include BMAD workflow metadata (`stepsCompleted: [1, 2, 3, 4, 5, 6, 7, 8]`, `output_folder`, `user_name`, personal paths like `/home/ahmed`). If this file is for the project repo, consider stripping tool-specific metadata or moving it to a comment block.

---

## Missing Specifics (Gaps vs. Companion)

| Topic | architecture.md | Status |
|-------|-----------------|--------|
| **ULID strategy** | Not mentioned | Missing |
| **PostgreSQL RLS** | Not mentioned | Missing |
| **Unified `relationships` table** | Not mentioned | Missing |
| **Transactional outbox pattern** | Not mentioned | Missing |
| **Event table schema** | Not mentioned | Missing |
| **Evidence presigned URL flow** | Not mentioned | Missing |
| **SSE for real-time updates** | Not mentioned | Missing |
| **Feature flags** | Mentioned in passing ("Consider feature flags") | Missing concrete approach |
| **12-week vertical slice roadmap** | Not mentioned | Missing |
| **Makefile / CLI commands** | Not mentioned | Missing |
| **Concrete DB indexes** | Not mentioned | Missing |
| **Frontend monorepo packages** | Not mentioned | Missing |
| **Contract test tools** | Mentions "Pact or custom OpenAPI validation" | Inconsistent — Companion specifies Schemathesis/Dredd |
| **E2E tool** | "Playwright or Cypress" | Inconsistent — Companion specifies Playwright |
| **Code generation tools** | Not mentioned | Missing |

---

## Minor Notes

- **Caching (Redis):** Listed as a decision. The companion marks Redis as "optional for MVP but recommended." architecture.md treats it as decided. Acceptable, but should note it's for sessions/cache, not a hard dependency for Week 1.
- **Blue/Green Deployments:** Appropriate for production, but for MVP staging/local, this is overkill. Worth noting "Blue/Green for production; simple rolling for MVP staging."
- **Data Encryption:** Mentions HashiCorp Vault / AWS KMS. Good, but the PRD's immediate concern is "encryption in transit and at rest" (TLS + RDS TDE/S3 SSE). Vault adds infrastructure. Clarify layers: cloud-provider managed keys for MVP, Vault for enterprise later.

---

## Summary

| Issue | Severity |
|-------|----------|
| OPA centralized service from Day 1 | **High** — contradicts MVP pragmatism |
| Kafka in initial communication pattern | **High** — contradicts PostgreSQL-first MVP |
| Go ORM instead of `sqlc` | **High** — tooling inconsistency |
| Full SSO vs. SSO readiness | **Medium** — scope risk |
| Duplicate Deployment Strategy section | **Low** — cleanup |
| Missing ULID, RLS, outbox, relationships table specifics | **Medium** — execution gaps |
| Missing frontend monorepo, code generation, Makefile | **Medium** — execution gaps |
| Frontmatter cleanup | **Low** — formatting |

**Overall:** The document captures the right *categories* of decisions but selects more operationally complex tools (OPA, Kafka, ORM, full SSO) than the PRD and companion allow for MVP. If engineering follows this document literally, the team will spend Weeks 1-4 on infrastructure instead of building the Control Plane. Align the tooling choices with the companion's pragmatic defaults and this becomes a solid executive summary of the architecture.
