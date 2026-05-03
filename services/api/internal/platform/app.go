package platform

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/oklog/ulid/v2"
)

type Config struct {
	CORSOrigin  string
	Version     string
	MinIOHealth string
	RedisAddr   string
}

type App struct {
	db              *sql.DB
	config          Config
	requestCount    atomic.Uint64
	requestFailures atomic.Uint64
	totalLatencyMs  atomic.Uint64
}

type Actor struct {
	ID           string   `json:"id"`
	TenantID     string   `json:"tenantId"`
	Name         string   `json:"name"`
	Email        string   `json:"email"`
	Role         string   `json:"role"`
	Persona      string   `json:"persona"`
	Region       string   `json:"region"`
	BusinessUnit string   `json:"businessUnit"`
	Roles        []string `json:"roles"`
}

type APIResponse struct {
	Data any            `json:"data"`
	Meta map[string]any `json:"meta,omitempty"`
}

type Problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail,omitempty"`
}

func NewApp(db *sql.DB, config Config) *App {
	return &App{db: db, config: config}
}

func (a *App) Bootstrap(ctx context.Context) error {
	if err := a.applySchema(ctx); err != nil {
		return err
	}
	var count int
	if err := a.db.QueryRowContext(ctx, `select count(*) from tenants`).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		return a.ResetDemo(ctx)
	}
	return nil
}

func (a *App) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", a.handleLive)
	mux.HandleFunc("GET /health/ready", a.handleReady)
	mux.HandleFunc("GET /health/deep", a.handleDeepHealth)
	mux.HandleFunc("GET /metrics", a.handleMetrics)
	mux.HandleFunc("GET /version", a.handleVersion)
	mux.HandleFunc("GET /auth/personas", a.withActor(a.handlePersonas))
	mux.HandleFunc("GET /permissions/check", a.withActor(a.handlePermissionCheck))
	mux.HandleFunc("GET /objects/{type}/{id}/timeline", a.withActor(a.handleObjectTimeline))
	mux.HandleFunc("GET /objects/{type}/{id}/summary", a.withActor(a.handleObjectSummary))
	mux.HandleFunc("GET /dashboard/executive", a.withActor(a.handleExecutiveDashboard))
	mux.HandleFunc("GET /tasks", a.withActor(a.handleTasks))
	mux.HandleFunc("GET /search", a.withActor(a.handleSearch))
	mux.HandleFunc("GET /risks", a.withActor(a.handleRisks))
	mux.HandleFunc("POST /risks", a.withActor(a.handleCreateRisk))
	mux.HandleFunc("GET /risks/{id}", a.withActor(a.handleRisk))
	mux.HandleFunc("PATCH /risks/{id}", a.withActor(a.handleUpdateRisk))
	mux.HandleFunc("GET /controls", a.withActor(a.handleControls))
	mux.HandleFunc("POST /controls", a.withActor(a.handleCreateControl))
	mux.HandleFunc("GET /controls/{id}", a.withActor(a.handleControl))
	mux.HandleFunc("PATCH /controls/{id}", a.withActor(a.handleUpdateControl))
	mux.HandleFunc("GET /controls/{id}/impact", a.withActor(a.handleControlImpact))
	mux.HandleFunc("GET /obligations", a.withActor(a.handleObligations))
	mux.HandleFunc("POST /obligations", a.withActor(a.handleCreateObligation))
	mux.HandleFunc("PATCH /obligations/{id}", a.withActor(a.handleUpdateObligation))
	mux.HandleFunc("GET /relationships", a.withActor(a.handleRelationships))
	mux.HandleFunc("POST /relationships", a.withActor(a.handleCreateRelationship))
	mux.HandleFunc("POST /relationships/{id}/approve", a.withActor(a.handleApproveRelationship))
	mux.HandleFunc("GET /evidence", a.withActor(a.handleEvidence))
	mux.HandleFunc("POST /evidence", a.withActor(a.handleCreateEvidence))
	mux.HandleFunc("POST /evidence/{id}/upload-url", a.withActor(a.handleEvidenceUploadURL))
	mux.HandleFunc("POST /evidence/{id}/download-url", a.withActor(a.handleEvidenceDownloadURL))
	mux.HandleFunc("POST /evidence/{id}/reuse", a.withActor(a.handleReuseEvidence))
	mux.HandleFunc("GET /rcsa", a.withActor(a.handleRCSAList))
	mux.HandleFunc("POST /rcsa/{id}/submit", a.withActor(a.handleSubmitRCSA))
	mux.HandleFunc("GET /audit-engagements", a.withActor(a.handleAuditEngagements))
	mux.HandleFunc("POST /audit-engagements", a.withActor(a.handleCreateAuditEngagement))
	mux.HandleFunc("GET /audit-tests", a.withActor(a.handleAuditTests))
	mux.HandleFunc("POST /audit-tests", a.withActor(a.handleCreateAuditTest))
	mux.HandleFunc("POST /audit-tests/{id}/fail", a.withActor(a.handleFailAuditTest))
	mux.HandleFunc("GET /findings", a.withActor(a.handleFindings))
	mux.HandleFunc("GET /findings/{id}", a.withActor(a.handleFinding))
	mux.HandleFunc("POST /obligations/{id}/gap", a.withActor(a.handleCreateComplianceGap))
	mux.HandleFunc("GET /issues", a.withActor(a.handleIssues))
	mux.HandleFunc("PATCH /issues/{id}", a.withActor(a.handleUpdateIssue))
	mux.HandleFunc("GET /action-plans", a.withActor(a.handleActionPlans))
	mux.HandleFunc("PATCH /action-plans/{id}", a.withActor(a.handleUpdateActionPlan))
	mux.HandleFunc("POST /tasks/{id}/complete", a.withActor(a.handleCompleteTask))
	mux.HandleFunc("GET /events", a.withActor(a.handleEvents))
	mux.HandleFunc("GET /policy-decisions", a.withActor(a.handlePolicyDecisions))
	mux.HandleFunc("POST /imports/{type}", a.withActor(a.handleImport))
	mux.HandleFunc("POST /exports/{type}", a.withActor(a.handleExport))
	mux.HandleFunc("POST /demo/reset", a.withActor(a.handleDemoReset))
	return a.cors(a.logRequests(mux))
}

func (a *App) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", a.config.CORSOrigin)
		w.Header().Set("Access-Control-Allow-Headers", "content-type, x-persona-id, x-request-id, x-correlation-id")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *App) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		a.relayOutbox(ctx)
		cancel()
		duration := time.Since(start).Milliseconds()
		a.requestCount.Add(1)
		a.totalLatencyMs.Add(uint64(duration))
		if recorder.status >= 500 {
			a.requestFailures.Add(1)
		}
		reqID := requestID(r)
		corrID := r.Header.Get("x-correlation-id")
		if corrID == "" {
			corrID = reqID
		}
		fmt.Printf(`{"level":"info","service":"api","method":%q,"path":%q,"status":%d,"durationMs":%d,"requestId":%q,"correlationId":%q}`+"\n",
			r.Method, r.URL.Path, recorder.status, duration, reqID, corrID)
	})
}

func (a *App) withActor(next func(http.ResponseWriter, *http.Request, Actor)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		personaID := r.Header.Get("x-persona-id")
		if personaID == "" {
			personaID = "usr-admin"
		}
		actor, err := a.actorByID(r.Context(), personaID)
		if err != nil {
			writeProblem(w, http.StatusUnauthorized, "Unknown persona", "Select a seeded demo persona.")
			return
		}
		next(w, r, actor)
	}
}

func (a *App) actorByID(ctx context.Context, id string) (Actor, error) {
	row := a.db.QueryRowContext(ctx, `select id, tenant_id, name, email, role, persona, region, business_unit from users where id=$1`, id)
	var actor Actor
	if err := row.Scan(&actor.ID, &actor.TenantID, &actor.Name, &actor.Email, &actor.Role, &actor.Persona, &actor.Region, &actor.BusinessUnit); err != nil {
		return Actor{}, err
	}
	actor.Roles = []string{actor.Role}
	return actor, nil
}

func (a *App) authorize(ctx context.Context, tx txer, actor Actor, action, objectType, objectID, region, ownerID, sensitivity string) error {
	allowed := actor.Role == "System Administrator" || actor.Role == "Administrator"
	if !allowed {
		switch action {
		case "read", "search", "view_dashboard":
			allowed = true
		case "submit_rcsa":
			allowed = actor.Role == "Control Owner" && (ownerID == "" || ownerID == actor.ID)
		case "fail_audit_test", "reuse_evidence":
			allowed = actor.Role == "Auditor" || actor.Role == "Internal Audit Director"
		case "create_gap", "create_obligation", "update_obligation":
			allowed = actor.Role == "Compliance Officer"
		case "create_risk", "update_risk":
			allowed = actor.Role == "Risk Manager"
		case "create_control", "update_control", "create_evidence", "complete_task", "update_action_plan":
			allowed = actor.Role == "Control Owner" || actor.Role == "Risk Manager"
		case "create_relationship", "approve_relationship":
			allowed = actor.Role == "Compliance Officer" || actor.Role == "Risk Manager" || actor.Role == "Internal Audit Director"
		case "create_audit_engagement", "create_audit_test", "update_issue":
			allowed = actor.Role == "Internal Audit Director" || actor.Role == "Auditor"
		case "import", "export":
			allowed = actor.Role == "System Administrator" || actor.Role == "Administrator" || actor.Role == "Risk Manager" || actor.Role == "Compliance Officer" || actor.Role == "Internal Audit Director"
		}
	}
	if allowed && region != "" && actor.Region != "Global" && actor.Region != region {
		allowed = false
	}
	if sensitivity == "Restricted" && actor.Role != "System Administrator" && actor.Role != "Internal Audit Director" && actor.Role != "Auditor" {
		allowed = false
	}
	decision := "allow"
	if !allowed {
		decision = "deny"
	}
	policyDecisionID := newID("pd")
	_, _ = tx.ExecContext(ctx, `insert into policy_decisions(id, tenant_id, actor_id, action, object_type, object_id, decision, reason, created_at)
		values($1,$2,$3,$4,$5,$6,$7,$8,now())`, policyDecisionID, actor.TenantID, actor.ID, action, objectType, objectID, decision, "embedded-rbac-abac")
	_ = a.insertEvent(ctx, tx, actor, "PolicyDecisionLogged", "PolicyDecision", policyDecisionID, map[string]any{"action": action, "objectType": objectType, "objectId": objectID, "decision": decision, "policyDecisionId": policyDecisionID})
	if !allowed {
		_ = a.insertEvent(ctx, tx, actor, "UserAccessDenied", objectType, objectID, map[string]any{"action": action, "region": region, "sensitivity": sensitivity, "policyDecisionId": policyDecisionID})
		return errors.New("access denied")
	}
	return nil
}

type txer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func writeJSON(w http.ResponseWriter, status int, data any, meta map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(APIResponse{Data: data, Meta: meta})
}

func writeProblem(w http.ResponseWriter, status int, title, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Problem{Type: "about:blank", Status: status, Title: title, Detail: detail})
}

func newID(prefix string) string {
	return fmt.Sprintf("%s-%s", prefix, ulid.Make().String())
}

func eventID() string {
	return newID("evt")
}

func likeQuery(q string) string {
	return "%" + strings.ToLower(strings.TrimSpace(q)) + "%"
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func requestID(r *http.Request) string {
	if value := r.Header.Get("x-request-id"); value != "" {
		return value
	}
	return newID("req")
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func tcpCheck(address string, timeout time.Duration) error {
	if address == "" {
		return nil
	}
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return err
	}
	_ = conn.Close()
	return nil
}
