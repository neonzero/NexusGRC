package platform

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Persona struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Role         string `json:"role"`
	Persona      string `json:"persona"`
	Region       string `json:"region"`
	BusinessUnit string `json:"businessUnit"`
}

type Control struct {
	ID                string `json:"id"`
	Title             string `json:"title"`
	Description       string `json:"description"`
	OwnerID           string `json:"ownerId"`
	OwnerName         string `json:"ownerName"`
	BusinessUnit      string `json:"businessUnit"`
	Region            string `json:"region"`
	Type              string `json:"type"`
	Frequency         string `json:"frequency"`
	Automation        string `json:"automation"`
	KeyControl        bool   `json:"keyControl"`
	Status            string `json:"status"`
	Effectiveness     string `json:"effectiveness"`
	RelationshipCount int    `json:"relationshipCount"`
}

type Risk struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	OwnerName     string `json:"ownerName"`
	BusinessUnit  string `json:"businessUnit"`
	Region        string `json:"region"`
	Category      string `json:"category"`
	InherentScore int    `json:"inherentScore"`
	ResidualScore int    `json:"residualScore"`
	Exposure      string `json:"exposure"`
	Trend         string `json:"trend"`
	Status        string `json:"status"`
}

type Obligation struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Requirement  string `json:"requirement"`
	Source       string `json:"source"`
	Domain       string `json:"domain"`
	Jurisdiction string `json:"jurisdiction"`
	Status       string `json:"status"`
	Coverage     string `json:"coverage"`
	Region       string `json:"region"`
}

type Relationship struct {
	ID               string         `json:"id"`
	SourceType       string         `json:"sourceType"`
	SourceID         string         `json:"sourceId"`
	SourceTitle      string         `json:"sourceTitle"`
	TargetType       string         `json:"targetType"`
	TargetID         string         `json:"targetId"`
	TargetTitle      string         `json:"targetTitle"`
	RelationshipType string         `json:"relationshipType"`
	Status           string         `json:"status"`
	Metadata         map[string]any `json:"metadata"`
}

func (a *App) handleLive(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "live"}, nil)
}

func (a *App) handleReady(w http.ResponseWriter, r *http.Request) {
	if err := a.db.PingContext(r.Context()); err != nil {
		writeProblem(w, http.StatusServiceUnavailable, "Not ready", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ready", "database": "ok"}, nil)
}

func (a *App) handleDeepHealth(w http.ResponseWriter, r *http.Request) {
	checks := map[string]any{"database": "ok", "redis": "skipped", "minio": "skipped"}
	status := http.StatusOK
	if err := a.db.PingContext(r.Context()); err != nil {
		checks["database"] = err.Error()
		status = http.StatusServiceUnavailable
	}
	if a.config.RedisAddr != "" {
		if err := tcpCheck(a.config.RedisAddr, 750*time.Millisecond); err != nil {
			checks["redis"] = err.Error()
			status = http.StatusServiceUnavailable
		} else {
			checks["redis"] = "ok"
		}
	}
	if a.config.MinIOHealth != "" {
		req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, a.config.MinIOHealth, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			checks["minio"] = err.Error()
			status = http.StatusServiceUnavailable
		} else {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode >= 300 {
				checks["minio"] = resp.Status
				status = http.StatusServiceUnavailable
			} else {
				checks["minio"] = "ok"
			}
		}
	}
	writeJSON(w, status, map[string]any{"status": map[bool]string{true: "deep-ready", false: "degraded"}[status == http.StatusOK], "checks": checks}, nil)
}

func (a *App) handleMetrics(w http.ResponseWriter, r *http.Request) {
	count := a.requestCount.Load()
	failures := a.requestFailures.Load()
	totalLatency := a.totalLatencyMs.Load()
	avg := uint64(0)
	if count > 0 {
		avg = totalLatency / count
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	_, _ = fmt.Fprintf(w, "# HELP nexusgrc_http_requests_total Total HTTP requests handled.\n# TYPE nexusgrc_http_requests_total counter\nnexusgrc_http_requests_total %d\n", count)
	_, _ = fmt.Fprintf(w, "# HELP nexusgrc_http_request_failures_total Total HTTP 5xx responses.\n# TYPE nexusgrc_http_request_failures_total counter\nnexusgrc_http_request_failures_total %d\n", failures)
	_, _ = fmt.Fprintf(w, "# HELP nexusgrc_http_request_duration_avg_ms Average request duration in milliseconds.\n# TYPE nexusgrc_http_request_duration_avg_ms gauge\nnexusgrc_http_request_duration_avg_ms %d\n", avg)
}

func (a *App) handleVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"name": "NexusGRC Prototype", "version": a.config.Version}, nil)
}

func (a *App) handlePersonas(w http.ResponseWriter, r *http.Request, actor Actor) {
	rows, err := a.q(r.Context()).QueryContext(r.Context(), `select id, name, role, persona, region, business_unit from users where tenant_id='ten-demo' order by
		case role
			when 'System Administrator' then 1
			when 'Risk Manager' then 2
			when 'Compliance Officer' then 3
			when 'Internal Audit Director' then 4
			when 'Auditor' then 5
			when 'Control Owner' then 6
			else 7
		end`)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Persona query failed", err.Error())
		return
	}
	defer rows.Close()
	var personas []Persona
	for rows.Next() {
		var p Persona
		if err := rows.Scan(&p.ID, &p.Name, &p.Role, &p.Persona, &p.Region, &p.BusinessUnit); err != nil {
			writeProblem(w, http.StatusInternalServerError, "Persona scan failed", err.Error())
			return
		}
		personas = append(personas, p)
	}
	writeJSON(w, http.StatusOK, personas, nil)
}

func (a *App) handleExecutiveDashboard(w http.ResponseWriter, r *http.Request, actor Actor) {
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Dashboard failed", err.Error())
		return
	}
	defer tx.Rollback()
	if err := a.authorize(r.Context(), tx, actor, "view_dashboard", "Dashboard", "executive", "", "", ""); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "Dashboard access denied.")
		return
	}
	var riskCount, elevatedRisks, weakControls, obligationsAtRisk, openFindings, openIssues, overdueTasks, events int
	_ = tx.QueryRowContext(r.Context(), `select count(*), count(*) filter(where exposure='Above appetite') from risks where tenant_id=$1 and deleted_at is null and (valid_from is null or valid_from <= now()) and (valid_to is null or valid_to >= now())`, actor.TenantID).Scan(&riskCount, &elevatedRisks)
	_ = tx.QueryRowContext(r.Context(), `select count(*) from controls where tenant_id=$1 and deleted_at is null and (valid_from is null or valid_from <= now()) and (valid_to is null or valid_to >= now()) and effectiveness in ('Partially effective','Ineffective','Not tested')`, actor.TenantID).Scan(&weakControls)
	_ = tx.QueryRowContext(r.Context(), `select count(*) from obligations where tenant_id=$1 and deleted_at is null and (valid_from is null or valid_from <= now()) and (valid_to is null or valid_to >= now()) and coverage='At risk'`, actor.TenantID).Scan(&obligationsAtRisk)
	_ = tx.QueryRowContext(r.Context(), `select count(*) from findings where tenant_id=$1 and status='Open'`, actor.TenantID).Scan(&openFindings)
	_ = tx.QueryRowContext(r.Context(), `select count(*) from issues where tenant_id=$1 and status in ('Open','In remediation')`, actor.TenantID).Scan(&openIssues)
	_ = tx.QueryRowContext(r.Context(), `select count(*) from tasks where tenant_id=$1 and status='Open' and due_at < current_date + interval '14 days'`, actor.TenantID).Scan(&overdueTasks)
	_ = tx.QueryRowContext(r.Context(), `select count(*) from events where tenant_id=$1`, actor.TenantID).Scan(&events)
	topRisks := a.listRisks(r.Context(), actor)
	controls := a.listControls(r.Context(), actor)
	writeJSON(w, http.StatusOK, map[string]any{
		"kpis": []map[string]any{
			{"label": "Tracked risks", "value": riskCount, "tone": "neutral"},
			{"label": "Risks above appetite", "value": elevatedRisks, "tone": "danger"},
			{"label": "Weak controls", "value": weakControls, "tone": "warning"},
			{"label": "Obligations at risk", "value": obligationsAtRisk, "tone": "warning"},
			{"label": "Open findings", "value": openFindings, "tone": "danger"},
			{"label": "Open issues", "value": openIssues, "tone": "warning"},
			{"label": "Due tasks", "value": overdueTasks, "tone": "neutral"},
			{"label": "Audit events", "value": events, "tone": "neutral"},
		},
		"topRisks":      topRisks,
		"controlHealth": controls,
		"scenario":      "Vendor Payment Management",
	}, nil)
	_ = tx.Commit()
}

func (a *App) handleTasks(w http.ResponseWriter, r *http.Request, actor Actor) {
	rows, err := a.q(r.Context()).QueryContext(r.Context(), `select t.id, t.object_type, t.object_id, t.title, t.description, coalesce(u.name,''), t.priority, t.status, t.due_at::text
		from tasks t left join users u on u.id=t.assignee_id
		where t.tenant_id=$1 and ($2 in ('System Administrator','Administrator','Executive Viewer','Risk Manager','Compliance Officer','Internal Audit Director') or t.assignee_id=$3)
		order by case t.status when 'Open' then 1 else 2 end, t.due_at`, actor.TenantID, actor.Role, actor.ID)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Task query failed", err.Error())
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, objectType, objectID, title, description, assignee, priority, status, due string
		if err := rows.Scan(&id, &objectType, &objectID, &title, &description, &assignee, &priority, &status, &due); err != nil {
			writeProblem(w, http.StatusInternalServerError, "Task scan failed", err.Error())
			return
		}
		items = append(items, map[string]any{"id": id, "objectType": objectType, "objectId": objectID, "title": title, "description": description, "assignee": assignee, "priority": priority, "status": status, "dueAt": due})
	}
	writeJSON(w, http.StatusOK, items, nil)
}

func (a *App) handleSearch(w http.ResponseWriter, r *http.Request, actor Actor) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	rows, err := a.q(r.Context()).QueryContext(r.Context(), `
		with query as (select websearch_to_tsquery('english', $2) tsq)
		select 'Risk' object_type, id, title, status, region, business_unit from risks, query where tenant_id=$1 and deleted_at is null and (valid_from is null or valid_from <= now()) and (valid_to is null or valid_to >= now()) and ($2='' or search_vector @@ query.tsq) and ($3='Global' or region=$3)
		union all
		select 'Control', id, title, status, region, business_unit from controls, query where tenant_id=$1 and deleted_at is null and (valid_from is null or valid_from <= now()) and (valid_to is null or valid_to >= now()) and ($2='' or search_vector @@ query.tsq) and ($3='Global' or region=$3)
		union all
		select 'Obligation', id, title, coverage, region, business_unit from obligations, query where tenant_id=$1 and deleted_at is null and (valid_from is null or valid_from <= now()) and (valid_to is null or valid_to >= now()) and ($2='' or search_vector @@ query.tsq) and ($3='Global' or region=$3)
		union all
		select 'Finding', id, title, status, region, business_unit from findings, query where tenant_id=$1 and ($2='' or search_vector @@ query.tsq) and ($3='Global' or region=$3)
		union all
		select 'Issue', id, title, status, region, business_unit from issues, query where tenant_id=$1 and ($2='' or search_vector @@ query.tsq) and ($3='Global' or region=$3)
		order by object_type, title`, actor.TenantID, q, actor.Region)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Search failed", err.Error())
		return
	}
	defer rows.Close()
	results := []map[string]any{}
	for rows.Next() {
		var objectType, id, title, status, region, bu string
		if err := rows.Scan(&objectType, &id, &title, &status, &region, &bu); err != nil {
			writeProblem(w, http.StatusInternalServerError, "Search scan failed", err.Error())
			return
		}
		results = append(results, map[string]any{"objectType": objectType, "id": id, "title": title, "status": status, "region": region, "businessUnit": bu})
	}
	writeJSON(w, http.StatusOK, results, map[string]any{"query": r.URL.Query().Get("q")})
}

func (a *App) handleRisks(w http.ResponseWriter, r *http.Request, actor Actor) {
	opts := parseQueryOptions(r)

	// Build base query
	query := `
		SELECT r.id, r.title, r.description, COALESCE(u.name,''),
		       r.business_unit, r.region, r.category, r.inherent_score,
		       r.residual_score, r.exposure, r.trend, r.status
		FROM risks r
		LEFT JOIN users u ON u.id=r.owner_id
		WHERE r.tenant_id=$1
		AND r.deleted_at IS NULL
		AND (r.valid_from IS NULL OR r.valid_from <= NOW())
		AND (r.valid_to IS NULL OR r.valid_to >= NOW())
	`
	args := []any{actor.TenantID}
	argPos := 2

	// Add region filter
	if actor.Region != "Global" {
		query += " AND r.region = $" + strconv.Itoa(argPos)
		args = append(args, actor.Region)
		argPos++
	}

	// Add search filter
	if opts.search != "" {
		query += " AND r.search_vector @@ websearch_to_tsquery('english', $" + strconv.Itoa(argPos) + ")"
		args = append(args, opts.search)
		argPos++
	}

	// Add additional filters
	for _, f := range opts.filters {
		switch f.field {
		case "status":
			query += " AND r.status = $" + strconv.Itoa(argPos)
			args = append(args, f.value)
			argPos++
		case "exposure":
			query += " AND r.exposure = $" + strconv.Itoa(argPos)
			args = append(args, f.value)
			argPos++
		case "category":
			query += " AND r.category = $" + strconv.Itoa(argPos)
			args = append(args, f.value)
			argPos++
		case "region":
			query += " AND r.region = $" + strconv.Itoa(argPos)
			args = append(args, f.value)
			argPos++
		case "trend":
			query += " AND r.trend = $" + strconv.Itoa(argPos)
			args = append(args, f.value)
			argPos++
		}
	}

	// Get total count
	countQuery := "SELECT COUNT(*) FROM (" + query + ") AS subq"
	var total int
	_ = a.q(r.Context()).QueryRowContext(r.Context(), countQuery, args...).Scan(&total)

	// Add sorting and pagination
	orderColumn := map[string]string{
		"title":          "r.title",
		"status":         "r.status",
		"exposure":       "r.exposure",
		"residualScore":  "r.residual_score",
		"inherentScore":  "r.inherent_score",
		"category":       "r.category",
		"region":         "r.region",
	}[opts.pagination.orderBy]
	if orderColumn == "" {
		orderColumn = "r.residual_score"
	}

	query += " ORDER BY " + orderColumn + " " + opts.pagination.orderDir
	query += " LIMIT $" + strconv.Itoa(argPos) + " OFFSET $" + strconv.Itoa(argPos+1)
	args = append(args, opts.pagination.perPage, opts.pagination.offset)

	rows, err := a.q(r.Context()).QueryContext(r.Context(), query, args...)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Risks query failed", err.Error())
		return
	}
	defer rows.Close()

	var items []Risk
	for rows.Next() {
		var item Risk
		if err := rows.Scan(&item.ID, &item.Title, &item.Description, &item.OwnerName,
			&item.BusinessUnit, &item.Region, &item.Category, &item.InherentScore,
			&item.ResidualScore, &item.Exposure, &item.Trend, &item.Status); err == nil {
			items = append(items, item)
		}
	}

	writePaginatedResponse(w, r, total, items, opts)
}

func (a *App) handleRisk(w http.ResponseWriter, r *http.Request, actor Actor) {
	risk, err := a.getRisk(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeProblem(w, http.StatusNotFound, "Risk not found", "The risk is not visible to this persona.")
		return
	}
	writeJSON(w, http.StatusOK, risk, nil)
}

func (a *App) listRisks(ctx context.Context, actor Actor) []Risk {
	rows, err := a.q(ctx).QueryContext(ctx, `select r.id, r.title, r.description, coalesce(u.name,''), r.business_unit, r.region, r.category, r.inherent_score, r.residual_score, r.exposure, r.trend, r.status
		from risks r left join users u on u.id=r.owner_id
		where r.tenant_id=$1 and r.deleted_at is null and (r.valid_from is null or r.valid_from <= now()) and (r.valid_to is null or r.valid_to >= now()) and ($2='Global' or r.region=$2)
		order by r.residual_score desc`, actor.TenantID, actor.Region)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var risks []Risk
	for rows.Next() {
		var item Risk
		if err := rows.Scan(&item.ID, &item.Title, &item.Description, &item.OwnerName, &item.BusinessUnit, &item.Region, &item.Category, &item.InherentScore, &item.ResidualScore, &item.Exposure, &item.Trend, &item.Status); err == nil {
			risks = append(risks, item)
		}
	}
	return risks
}

func (a *App) getRisk(ctx context.Context, actor Actor, id string) (Risk, error) {
	var item Risk
	err := a.q(ctx).QueryRowContext(ctx, `select r.id, r.title, r.description, coalesce(u.name,''), r.business_unit, r.region, r.category, r.inherent_score, r.residual_score, r.exposure, r.trend, r.status
		from risks r left join users u on u.id=r.owner_id
		where r.tenant_id=$1 and r.id=$2 and r.deleted_at is null and (r.valid_from is null or r.valid_from <= now()) and (r.valid_to is null or r.valid_to >= now()) and ($3='Global' or r.region=$3)`, actor.TenantID, id, actor.Region).
		Scan(&item.ID, &item.Title, &item.Description, &item.OwnerName, &item.BusinessUnit, &item.Region, &item.Category, &item.InherentScore, &item.ResidualScore, &item.Exposure, &item.Trend, &item.Status)
	return item, err
}

func (a *App) handleControls(w http.ResponseWriter, r *http.Request, actor Actor) {
	opts := parseQueryOptions(r)

	// Build base query
	query := `
		SELECT c.id, c.title, c.description, c.owner_id, COALESCE(u.name,''),
		       c.business_unit, c.region, c.type, c.frequency, c.automation,
		       c.key_control, c.status, c.effectiveness,
		       (SELECT COUNT(*) FROM relationships r
		        WHERE r.tenant_id=c.tenant_id
		        AND (r.source_id=c.id OR r.target_id=c.id)
		        AND r.status='Active') relationship_count
		FROM controls c
		LEFT JOIN users u ON u.id=c.owner_id
		WHERE c.tenant_id=$1
		AND c.deleted_at IS NULL
		AND (c.valid_from IS NULL OR c.valid_from <= NOW())
		AND (c.valid_to IS NULL OR c.valid_to >= NOW())
	`
	args := []any{actor.TenantID}
	argPos := 2

	// Add region filter
	if actor.Region != "Global" {
		query += " AND c.region = $" + strconv.Itoa(argPos)
		args = append(args, actor.Region)
		argPos++
	}

	// Add search filter
	if opts.search != "" {
		query += " AND c.search_vector @@ websearch_to_tsquery('english', $" + strconv.Itoa(argPos) + ")"
		args = append(args, opts.search)
		argPos++
	}

	// Add additional filters
	for _, f := range opts.filters {
		switch f.field {
		case "status":
			query += " AND c.status = $" + strconv.Itoa(argPos)
			args = append(args, f.value)
			argPos++
		case "effectiveness":
			query += " AND c.effectiveness = $" + strconv.Itoa(argPos)
			args = append(args, f.value)
			argPos++
		case "type":
			query += " AND c.type = $" + strconv.Itoa(argPos)
			args = append(args, f.value)
			argPos++
		case "region":
			query += " AND c.region = $" + strconv.Itoa(argPos)
			args = append(args, f.value)
			argPos++
		case "keyControl":
			if f.value == "true" {
				query += " AND c.key_control = true"
			} else if f.value == "false" {
				query += " AND c.key_control = false"
			}
		}
	}

	// Get total count
	countQuery := "SELECT COUNT(*) FROM (" + query + ") AS subq"
	var total int
	_ = a.q(r.Context()).QueryRowContext(r.Context(), countQuery, args...).Scan(&total)

	// Add sorting and pagination
	orderColumn := map[string]string{
		"title":         "c.title",
		"status":        "c.status",
		"effectiveness": "c.effectiveness",
		"frequency":     "c.frequency",
		"type":          "c.type",
		"region":        "c.region",
	}[opts.pagination.orderBy]
	if orderColumn == "" {
		orderColumn = "c.title"
	}

	query += " ORDER BY " + orderColumn + " " + opts.pagination.orderDir
	query += " LIMIT $" + strconv.Itoa(argPos) + " OFFSET $" + strconv.Itoa(argPos+1)
	args = append(args, opts.pagination.perPage, opts.pagination.offset)

	rows, err := a.q(r.Context()).QueryContext(r.Context(), query, args...)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Controls query failed", err.Error())
		return
	}
	defer rows.Close()

	var items []Control
	for rows.Next() {
		var c Control
		if err := rows.Scan(&c.ID, &c.Title, &c.Description, &c.OwnerID, &c.OwnerName,
			&c.BusinessUnit, &c.Region, &c.Type, &c.Frequency, &c.Automation,
			&c.KeyControl, &c.Status, &c.Effectiveness, &c.RelationshipCount); err == nil {
			items = append(items, c)
		}
	}

	writePaginatedResponse(w, r, total, items, opts)
}

func (a *App) handleControl(w http.ResponseWriter, r *http.Request, actor Actor) {
	control, err := a.getControl(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeProblem(w, http.StatusNotFound, "Control not found", "The control is not visible to this persona.")
		return
	}
	writeJSON(w, http.StatusOK, control, nil)
}

func (a *App) listControls(ctx context.Context, actor Actor) []Control {
	rows, err := a.q(ctx).QueryContext(ctx, `select c.id, c.title, c.description, c.owner_id, coalesce(u.name,''), c.business_unit, c.region, c.type, c.frequency, c.automation, c.key_control, c.status, c.effectiveness,
		(select count(*) from relationships r where r.tenant_id=c.tenant_id and (r.source_id=c.id or r.target_id=c.id) and r.status='Active') relationship_count
		from controls c left join users u on u.id=c.owner_id
		where c.tenant_id=$1 and c.deleted_at is null and (c.valid_from is null or c.valid_from <= now()) and (c.valid_to is null or c.valid_to >= now()) and ($2='Global' or c.region=$2)
		order by c.title`, actor.TenantID, actor.Region)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var items []Control
	for rows.Next() {
		var c Control
		if err := rows.Scan(&c.ID, &c.Title, &c.Description, &c.OwnerID, &c.OwnerName, &c.BusinessUnit, &c.Region, &c.Type, &c.Frequency, &c.Automation, &c.KeyControl, &c.Status, &c.Effectiveness, &c.RelationshipCount); err == nil {
			items = append(items, c)
		}
	}
	return items
}

func (a *App) getControl(ctx context.Context, actor Actor, id string) (Control, error) {
	var c Control
	err := a.q(ctx).QueryRowContext(ctx, `select c.id, c.title, c.description, c.owner_id, coalesce(u.name,''), c.business_unit, c.region, c.type, c.frequency, c.automation, c.key_control, c.status, c.effectiveness,
		(select count(*) from relationships r where r.tenant_id=c.tenant_id and (r.source_id=c.id or r.target_id=c.id) and r.status='Active')
		from controls c left join users u on u.id=c.owner_id
		where c.tenant_id=$1 and c.id=$2 and c.deleted_at is null and (c.valid_from is null or c.valid_from <= now()) and (c.valid_to is null or c.valid_to >= now()) and ($3='Global' or c.region=$3)`, actor.TenantID, id, actor.Region).
		Scan(&c.ID, &c.Title, &c.Description, &c.OwnerID, &c.OwnerName, &c.BusinessUnit, &c.Region, &c.Type, &c.Frequency, &c.Automation, &c.KeyControl, &c.Status, &c.Effectiveness, &c.RelationshipCount)
	return c, err
}

func (a *App) handleControlImpact(w http.ResponseWriter, r *http.Request, actor Actor) {
	id := r.PathValue("id")
	control, err := a.getControl(r.Context(), actor, id)
	if err != nil {
		writeProblem(w, http.StatusNotFound, "Control not found", "The control is not visible to this persona.")
		return
	}
	risks := []Risk{}
	rows, _ := a.q(r.Context()).QueryContext(r.Context(), `select r.id, r.title, r.description, coalesce(u.name,''), r.business_unit, r.region, r.category, r.inherent_score, r.residual_score, r.exposure, r.trend, r.status
		from relationships rel join risks r on r.id=rel.source_id left join users u on u.id=r.owner_id
		where rel.tenant_id=$1 and rel.target_type='Control' and rel.target_id=$2 and rel.source_type='Risk'`, actor.TenantID, id)
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var item Risk
			_ = rows.Scan(&item.ID, &item.Title, &item.Description, &item.OwnerName, &item.BusinessUnit, &item.Region, &item.Category, &item.InherentScore, &item.ResidualScore, &item.Exposure, &item.Trend, &item.Status)
			risks = append(risks, item)
		}
	}
	obligations := a.queryObligations(r.Context(), actor, `join relationships rel on rel.target_id=o.id and rel.target_type='Obligation' where o.tenant_id=$1 and rel.source_type='Control' and rel.source_id=$2`, id)
	findings := a.queryFindings(r.Context(), actor, `and control_id=$3`, id)
	issues := a.queryIssues(r.Context(), actor, `and source_id in (select id from findings where control_id=$3 union select id from controls where id=$3)`, id)
	writeJSON(w, http.StatusOK, map[string]any{"control": control, "risks": risks, "obligations": obligations, "findings": findings, "issues": issues}, nil)
}

func (a *App) handleObligations(w http.ResponseWriter, r *http.Request, actor Actor) {
	writeJSON(w, http.StatusOK, a.queryObligations(r.Context(), actor, "", ""), nil)
}

func (a *App) queryObligations(ctx context.Context, actor Actor, joinAndWhere string, extra string) []Obligation {
	query := `select o.id, o.title, o.requirement, o.source, o.domain, o.jurisdiction, o.status, o.coverage, o.region from obligations o `
	args := []any{actor.TenantID}
	if joinAndWhere == "" {
		query += `where o.tenant_id=$1 and o.deleted_at is null and (o.valid_from is null or o.valid_from <= now()) and (o.valid_to is null or o.valid_to >= now()) and ($2='Global' or o.region=$2)`
		args = append(args, actor.Region)
	} else {
		query += joinAndWhere + ` and o.deleted_at is null and (o.valid_from is null or o.valid_from <= now()) and (o.valid_to is null or o.valid_to >= now()) and ($3='Global' or o.region=$3)`
		args = append(args, extra, actor.Region)
	}
	query += ` order by o.title`
	rows, err := a.q(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var items []Obligation
	for rows.Next() {
		var item Obligation
		if err := rows.Scan(&item.ID, &item.Title, &item.Requirement, &item.Source, &item.Domain, &item.Jurisdiction, &item.Status, &item.Coverage, &item.Region); err == nil {
			items = append(items, item)
		}
	}
	return items
}

func (a *App) handleRelationships(w http.ResponseWriter, r *http.Request, actor Actor) {
	sourceType := r.URL.Query().Get("sourceType")
	sourceID := r.URL.Query().Get("sourceId")
	rows, err := a.q(r.Context()).QueryContext(r.Context(), `select id, source_type, source_id, target_type, target_id, relationship_type, status, metadata
		from relationships
		where tenant_id=$1 and ($2='' or source_type=$2) and ($3='' or source_id=$3)
		order by relationship_type`, actor.TenantID, sourceType, sourceID)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Relationship query failed", err.Error())
		return
	}
	items := []Relationship{}
	for rows.Next() {
		var rel Relationship
		var raw []byte
		if err := rows.Scan(&rel.ID, &rel.SourceType, &rel.SourceID, &rel.TargetType, &rel.TargetID, &rel.RelationshipType, &rel.Status, &raw); err != nil {
			writeProblem(w, http.StatusInternalServerError, "Relationship scan failed", err.Error())
			return
		}
		_ = json.Unmarshal(raw, &rel.Metadata)
		items = append(items, rel)
	}
	rows.Close()
	for idx := range items {
		items[idx].SourceTitle = a.lookupTitle(r.Context(), actor.TenantID, items[idx].SourceType, items[idx].SourceID)
		items[idx].TargetTitle = a.lookupTitle(r.Context(), actor.TenantID, items[idx].TargetType, items[idx].TargetID)
	}
	writeJSON(w, http.StatusOK, items, nil)
}

func (a *App) lookupTitle(ctx context.Context, tenantID, objectType, id string) string {
	table := map[string]string{"Risk": "risks", "Control": "controls", "Obligation": "obligations", "Evidence": "evidence", "AuditTest": "audit_tests", "Finding": "findings", "Issue": "issues"}[objectType]
	if table == "" {
		return id
	}
	var title string
	if err := a.q(ctx).QueryRowContext(ctx, fmt.Sprintf(`select title from %s where tenant_id=$1 and id=$2`, table), tenantID, id).Scan(&title); err != nil {
		return id
	}
	return title
}

func (a *App) handleEvidence(w http.ResponseWriter, r *http.Request, actor Actor) {
	rows, err := a.q(r.Context()).QueryContext(r.Context(), `select id, title, description, file_name, sensitivity, region, business_unit, version_label, checksum, status
		from evidence where tenant_id=$1 and ($2='Global' or region=$2) order by created_at desc`, actor.TenantID, actor.Region)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Evidence query failed", err.Error())
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, title, description, fileName, sensitivity, region, bu, version, checksum, status string
		_ = rows.Scan(&id, &title, &description, &fileName, &sensitivity, &region, &bu, &version, &checksum, &status)
		items = append(items, map[string]any{"id": id, "title": title, "description": description, "fileName": fileName, "sensitivity": sensitivity, "region": region, "businessUnit": bu, "version": version, "checksum": checksum, "status": status})
	}
	writeJSON(w, http.StatusOK, items, nil)
}

func (a *App) handleReuseEvidence(w http.ResponseWriter, r *http.Request, actor Actor) {
	id := r.PathValue("id")
	var region, owner, sensitivity string
	if err := a.q(r.Context()).QueryRowContext(r.Context(), `select region, owner_id, sensitivity from evidence where tenant_id=$1 and id=$2`, actor.TenantID, id).Scan(&region, &owner, &sensitivity); err != nil {
		writeProblem(w, http.StatusNotFound, "Evidence not found", "Evidence is not visible to this persona.")
		return
	}
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Evidence reuse failed", err.Error())
		return
	}
	defer tx.Rollback()
	if err := a.authorize(r.Context(), tx, actor, "reuse_evidence", "Evidence", id, region, owner, sensitivity); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "Evidence reuse denied.")
		return
	}
	_, _ = tx.ExecContext(r.Context(), `insert into relationships(id, tenant_id, source_type, source_id, target_type, target_id, relationship_type, status, metadata)
		values($1,$2,'Evidence',$3,'AuditTest','test-duplicate','Supports','Active','{"reuse":"Auditor linked reusable control evidence to the audit test"}')
		on conflict(id) do nothing`, "rel-ev-test", actor.TenantID, id)
	_ = a.insertEvent(r.Context(), tx, actor, "EvidenceReused", "Evidence", id, map[string]any{"targetType": "AuditTest", "targetId": "test-duplicate"})
	if err := tx.Commit(); err != nil {
		writeProblem(w, http.StatusInternalServerError, "Evidence reuse failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "Evidence reused for audit testing", "evidenceId": id, "targetId": "test-duplicate"}, nil)
}

func (a *App) handleSubmitRCSA(w http.ResponseWriter, r *http.Request, actor Actor) {
	id := r.PathValue("id")
	var controlID, assignee, region string
	if err := a.q(r.Context()).QueryRowContext(r.Context(), `select r.control_id, r.assigned_to, c.region from rcsa_assessments r join controls c on c.id=r.control_id where r.tenant_id=$1 and r.id=$2`, actor.TenantID, id).Scan(&controlID, &assignee, &region); err != nil {
		writeProblem(w, http.StatusNotFound, "RCSA not found", "The assessment is not visible to this persona.")
		return
	}
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "RCSA submission failed", err.Error())
		return
	}
	defer tx.Rollback()
	if err := a.authorize(r.Context(), tx, actor, "submit_rcsa", "RCSA", id, region, assignee, "Internal"); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "Only the assigned control owner can submit this RCSA.")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `update rcsa_assessments set status='Submitted', rating='Partially effective', submitted_at=now(), updated_at=now() where tenant_id=$1 and id=$2`, actor.TenantID, id); err != nil {
		writeProblem(w, http.StatusInternalServerError, "RCSA update failed", err.Error())
		return
	}
	if _, err := tx.ExecContext(r.Context(), `update controls set effectiveness='Partially effective', last_tested_at=now(), updated_at=now(), version=version+1 where tenant_id=$1 and id=$2`, actor.TenantID, controlID); err != nil {
		writeProblem(w, http.StatusInternalServerError, "Control update failed", err.Error())
		return
	}
	if _, err := tx.ExecContext(r.Context(), `update risks set residual_score=18, exposure='Above appetite', trend='Increasing', status='Action required', updated_at=now(), version=version+1
		where tenant_id=$1 and id in (select source_id from relationships where tenant_id=$1 and source_type='Risk' and target_type='Control' and target_id=$2)`, actor.TenantID, controlID); err != nil {
		writeProblem(w, http.StatusInternalServerError, "Risk update failed", err.Error())
		return
	}
	if _, err := tx.ExecContext(r.Context(), `update obligations set coverage='At risk', updated_at=now(), version=version+1
		where tenant_id=$1 and id in (select target_id from relationships where tenant_id=$1 and source_type='Control' and target_type='Obligation' and source_id=$2)`, actor.TenantID, controlID); err != nil {
		writeProblem(w, http.StatusInternalServerError, "Obligation update failed", err.Error())
		return
	}
	_, _ = tx.ExecContext(r.Context(), `update tasks set status='Completed', updated_at=now() where tenant_id=$1 and object_type='RCSA' and object_id=$2`, actor.TenantID, id)
	for _, evt := range []string{"RCSASubmitted", "ControlEffectivenessChanged", "RiskScoreChanged", "ObligationCoverageFlagged", "DashboardProjectionUpdated"} {
		_ = a.insertEvent(r.Context(), tx, actor, evt, "Control", controlID, map[string]any{"rcsaId": id, "effectiveness": "Partially effective", "residualRisk": 18})
	}
	if err := tx.Commit(); err != nil {
		writeProblem(w, http.StatusInternalServerError, "RCSA commit failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "RCSA submitted; risk exposure and obligation coverage updated", "controlId": controlID}, nil)
}

func (a *App) handleAuditEngagements(w http.ResponseWriter, r *http.Request, actor Actor) {
	rows, err := a.q(r.Context()).QueryContext(r.Context(), `select id, title, scope, status, risk_based_reason, starts_at::text, ends_at::text, region, business_unit
		from audit_engagements where tenant_id=$1 and ($2='Global' or region=$2) order by starts_at`, actor.TenantID, actor.Region)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Engagement query failed", err.Error())
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, title, scope, status, reason, starts, ends, region, bu string
		_ = rows.Scan(&id, &title, &scope, &status, &reason, &starts, &ends, &region, &bu)
		items = append(items, map[string]any{"id": id, "title": title, "scope": scope, "status": status, "riskBasedReason": reason, "startsAt": starts, "endsAt": ends, "region": region, "businessUnit": bu})
	}
	writeJSON(w, http.StatusOK, items, nil)
}

func (a *App) handleAuditTests(w http.ResponseWriter, r *http.Request, actor Actor) {
	rows, err := a.q(r.Context()).QueryContext(r.Context(), `select t.id, t.title, t.procedure, t.requested_evidence, t.result, t.conclusion, t.status, t.region, c.title
		from audit_tests t join controls c on c.id=t.control_id
		where t.tenant_id=$1 and ($2='Global' or t.region=$2) order by t.title`, actor.TenantID, actor.Region)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Audit test query failed", err.Error())
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, title, procedure, evidence, result, conclusion, status, region, control string
		_ = rows.Scan(&id, &title, &procedure, &evidence, &result, &conclusion, &status, &region, &control)
		items = append(items, map[string]any{"id": id, "title": title, "procedure": procedure, "requestedEvidence": evidence, "result": result, "conclusion": conclusion, "status": status, "region": region, "control": control})
	}
	writeJSON(w, http.StatusOK, items, nil)
}

func (a *App) handleFailAuditTest(w http.ResponseWriter, r *http.Request, actor Actor) {
	id := r.PathValue("id")
	var controlID, region string
	if err := a.q(r.Context()).QueryRowContext(r.Context(), `select control_id, region from audit_tests where tenant_id=$1 and id=$2`, actor.TenantID, id).Scan(&controlID, &region); err != nil {
		writeProblem(w, http.StatusNotFound, "Audit test not found", "The audit test is not visible to this persona.")
		return
	}
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Audit test failed", err.Error())
		return
	}
	defer tx.Rollback()
	if err := a.authorize(r.Context(), tx, actor, "fail_audit_test", "AuditTest", id, region, "", "Internal"); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot perform the audit test.")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `update audit_tests set result='Failed', conclusion='Exception handling was incomplete for sampled duplicate invoice alerts.', status='Failed', performed_at=now(), updated_at=now() where tenant_id=$1 and id=$2`, actor.TenantID, id); err != nil {
		writeProblem(w, http.StatusInternalServerError, "Audit test update failed", err.Error())
		return
	}
	_, _ = tx.ExecContext(r.Context(), `update controls set effectiveness='Ineffective', last_tested_at=now(), updated_at=now(), version=version+1 where tenant_id=$1 and id=$2`, actor.TenantID, controlID)
	_, _ = tx.ExecContext(r.Context(), `update tasks set status='Completed', updated_at=now() where tenant_id=$1 and object_type='AuditTest' and object_id=$2`, actor.TenantID, id)
	findingID := "fnd-duplicate-test"
	issueID := "iss-duplicate-remediation"
	actionID := "act-tune-duplicate-monitoring"
	_, _ = tx.ExecContext(r.Context(), `insert into findings(id, tenant_id, audit_test_id, control_id, risk_id, obligation_id, title, description, severity, status, owner_id, region, business_unit)
		values($1,$2,$3,$4,'risk-duplicate','obl-antifraud','Duplicate invoice detection exceptions not consistently remediated','Audit testing found unresolved duplicate invoice alerts without timely business disposition or documented blocked-payment evidence.','High','Open','usr-audit-director',$5,'Internal Audit')
		on conflict(id) do update set status='Open', updated_at=now()`, findingID, actor.TenantID, id, controlID, region)
	_, _ = tx.ExecContext(r.Context(), `insert into issues(id, tenant_id, source_type, source_id, title, description, severity, status, owner_id, due_at, region, business_unit)
		values($1,$2,'Finding',$3,'Remediate duplicate invoice monitoring workflow','Tune duplicate invoice matching, enforce investigation SLA, and evidence closure for every alert.','High','In remediation','usr-owner',current_date + interval '30 days',$4,'Finance Operations')
		on conflict(id) do update set status='In remediation', updated_at=now()`, issueID, actor.TenantID, findingID, region)
	_, _ = tx.ExecContext(r.Context(), `insert into action_plans(id, tenant_id, issue_id, title, description, owner_id, status, due_at)
		values($1,$2,$3,'Tune duplicate invoice rule and closure evidence','Update matching thresholds, require blocked-payment evidence, and add weekly exception review sign-off.','usr-owner','Open',current_date + interval '21 days')
		on conflict(id) do update set status='Open', updated_at=now()`, actionID, actor.TenantID, issueID)
	_, _ = tx.ExecContext(r.Context(), `insert into tasks(id, tenant_id, object_type, object_id, title, description, assignee_id, priority, status, due_at)
		values('task-action-plan',$1,'ActionPlan',$2,'Remediate duplicate invoice monitoring','Complete the corrective action plan created from the audit finding.','usr-owner','High','Open',current_date + interval '21 days')
		on conflict(id) do update set status='Open', updated_at=now()`, actor.TenantID, actionID)
	relationshipRows := []struct{ id, sourceType, sourceID, targetType, targetID, rel string }{
		{"rel-test-finding", "AuditTest", id, "Finding", findingID, "Produces"},
		{"rel-finding-risk", "Finding", findingID, "Risk", "risk-duplicate", "Impacts"},
		{"rel-finding-control", "Finding", findingID, "Control", controlID, "Concerns"},
		{"rel-finding-obligation", "Finding", findingID, "Obligation", "obl-antifraud", "Impacts"},
		{"rel-finding-issue", "Finding", findingID, "Issue", issueID, "Creates"},
		{"rel-issue-action", "Issue", issueID, "ActionPlan", actionID, "RemediatedBy"},
	}
	for _, rel := range relationshipRows {
		_, _ = tx.ExecContext(r.Context(), `insert into relationships(id, tenant_id, source_type, source_id, target_type, target_id, relationship_type, status, metadata)
			values($1,$2,$3,$4,$5,$6,$7,'Active','{}') on conflict(id) do nothing`, rel.id, actor.TenantID, rel.sourceType, rel.sourceID, rel.targetType, rel.targetID, rel.rel)
	}
	for _, evt := range []string{"AuditTestFailed", "FindingCreated", "IssueCreated", "ActionPlanCreated", "DashboardProjectionUpdated"} {
		_ = a.insertEvent(r.Context(), tx, actor, evt, "AuditTest", id, map[string]any{"findingId": findingID, "issueId": issueID, "actionPlanId": actionID})
	}
	if err := tx.Commit(); err != nil {
		writeProblem(w, http.StatusInternalServerError, "Audit test commit failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "Failed test created a finding, issue, action plan, relationships, and events", "findingId": findingID, "issueId": issueID, "actionPlanId": actionID}, nil)
}

func (a *App) handleFindings(w http.ResponseWriter, r *http.Request, actor Actor) {
	writeJSON(w, http.StatusOK, a.queryFindings(r.Context(), actor, "", ""), nil)
}

func (a *App) handleFinding(w http.ResponseWriter, r *http.Request, actor Actor) {
	id := r.PathValue("id")
	items := a.queryFindings(r.Context(), actor, `and f.id=$3`, id)
	if len(items) == 0 {
		tx, _ := a.q(r.Context()).BeginTx(r.Context(), nil)
		if tx != nil {
			_ = a.authorize(r.Context(), tx, actor, "read", "Finding", id, "Region B", "", "Restricted")
			_ = tx.Commit()
		}
		writeProblem(w, http.StatusNotFound, "Finding not found", "The finding is not visible to this persona.")
		return
	}
	writeJSON(w, http.StatusOK, items[0], nil)
}

func (a *App) queryFindings(ctx context.Context, actor Actor, extraWhere string, extra string) []map[string]any {
	query := `select f.id, f.title, f.description, f.severity, f.status, coalesce(u.name,''), f.region, f.business_unit, coalesce(c.title,''), coalesce(r.title,''), coalesce(o.title,'')
		from findings f left join users u on u.id=f.owner_id left join controls c on c.id=f.control_id left join risks r on r.id=f.risk_id left join obligations o on o.id=f.obligation_id
		where f.tenant_id=$1 and ($2='Global' or f.region=$2) `
	args := []any{actor.TenantID, actor.Region}
	if extraWhere != "" {
		query += extraWhere
		args = append(args, extra)
	}
	query += ` order by f.created_at desc`
	rows, err := a.q(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, title, description, severity, status, owner, region, bu, control, risk, obligation string
		_ = rows.Scan(&id, &title, &description, &severity, &status, &owner, &region, &bu, &control, &risk, &obligation)
		items = append(items, map[string]any{"id": id, "title": title, "description": description, "severity": severity, "status": status, "owner": owner, "region": region, "businessUnit": bu, "control": control, "risk": risk, "obligation": obligation})
	}
	return items
}

func (a *App) handleCreateComplianceGap(w http.ResponseWriter, r *http.Request, actor Actor) {
	id := r.PathValue("id")
	var region string
	if err := a.q(r.Context()).QueryRowContext(r.Context(), `select region from obligations where tenant_id=$1 and id=$2`, actor.TenantID, id).Scan(&region); err != nil {
		writeProblem(w, http.StatusNotFound, "Obligation not found", "The obligation is not visible to this persona.")
		return
	}
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Gap creation failed", err.Error())
		return
	}
	defer tx.Rollback()
	if err := a.authorize(r.Context(), tx, actor, "create_gap", "Obligation", id, region, "", "Internal"); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot create compliance gaps.")
		return
	}
	issueID := "iss-compliance-gap-" + strings.TrimPrefix(id, "obl-")
	actionID := "act-compliance-gap-" + strings.TrimPrefix(id, "obl-")
	_, _ = tx.ExecContext(r.Context(), `update obligations set coverage='Gap', status='Gap identified', updated_at=now() where tenant_id=$1 and id=$2`, actor.TenantID, id)
	_, _ = tx.ExecContext(r.Context(), `insert into issues(id, tenant_id, source_type, source_id, title, description, severity, status, owner_id, due_at, region, business_unit)
		values($1,$2,'Obligation',$3,'Compliance coverage gap requires remediation','Map an approved control or document a compensating control for the obligation.','Medium','Open','usr-compliance',current_date + interval '30 days',$4,'Compliance')
		on conflict(id) do update set status='Open', updated_at=now()`, issueID, actor.TenantID, id, region)
	_, _ = tx.ExecContext(r.Context(), `insert into action_plans(id, tenant_id, issue_id, title, description, owner_id, status, due_at)
		values($1,$2,$3,'Map obligation to an approved control','Confirm coverage, request control owner evidence, and approve the mapping.','usr-compliance','Open',current_date + interval '20 days')
		on conflict(id) do update set status='Open', updated_at=now()`, actionID, actor.TenantID, issueID)
	_ = a.insertEvent(r.Context(), tx, actor, "ComplianceGapCreated", "Obligation", id, map[string]any{"issueId": issueID, "actionPlanId": actionID})
	_ = a.insertEvent(r.Context(), tx, actor, "IssueCreated", "Issue", issueID, map[string]any{"sourceType": "Obligation", "sourceId": id})
	if err := tx.Commit(); err != nil {
		writeProblem(w, http.StatusInternalServerError, "Gap commit failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "Compliance gap created with issue and action plan", "issueId": issueID, "actionPlanId": actionID}, nil)
}

func (a *App) handleIssues(w http.ResponseWriter, r *http.Request, actor Actor) {
	opts := parseQueryOptions(r)

	// Build base query
	query := `
		SELECT i.id, i.source_type, i.source_id, i.title, i.description,
		       i.severity, i.status, COALESCE(u.name,''), i.due_at::text,
		       i.region, i.business_unit
		FROM issues i
		LEFT JOIN users u ON u.id=i.owner_id
		WHERE i.tenant_id=$1
	`
	args := []any{actor.TenantID}
	argPos := 2

	// Add region filter
	if actor.Region != "Global" {
		query += " AND i.region = $" + strconv.Itoa(argPos)
		args = append(args, actor.Region)
		argPos++
	}

	// Add search filter
	if opts.search != "" {
		query += " AND (i.title ILIKE $" + strconv.Itoa(argPos) + " OR i.description ILIKE $" + strconv.Itoa(argPos) + ")"
		args = append(args, "%" + opts.search + "%")
		argPos++
	}

	// Add additional filters
	for _, f := range opts.filters {
		switch f.field {
		case "status":
			query += " AND i.status = $" + strconv.Itoa(argPos)
			args = append(args, f.value)
			argPos++
		case "severity":
			query += " AND i.severity = $" + strconv.Itoa(argPos)
			args = append(args, f.value)
			argPos++
		case "sourceType":
			query += " AND i.source_type = $" + strconv.Itoa(argPos)
			args = append(args, f.value)
			argPos++
		case "region":
			query += " AND i.region = $" + strconv.Itoa(argPos)
			args = append(args, f.value)
			argPos++
		}
	}

	// Get total count
	countQuery := "SELECT COUNT(*) FROM (" + query + ") AS subq"
	var total int
	_ = a.q(r.Context()).QueryRowContext(r.Context(), countQuery, args...).Scan(&total)

	// Add sorting and pagination
	orderColumn := map[string]string{
		"title":     "i.title",
		"status":    "i.status",
		"severity":  "i.severity",
		"dueAt":     "i.due_at",
		"createdAt": "i.created_at",
	}[opts.pagination.orderBy]
	if orderColumn == "" {
		orderColumn = "i.created_at"
	}

	query += " ORDER BY " + orderColumn + " " + opts.pagination.orderDir
	query += " LIMIT $" + strconv.Itoa(argPos) + " OFFSET $" + strconv.Itoa(argPos+1)
	args = append(args, opts.pagination.perPage, opts.pagination.offset)

	rows, err := a.q(r.Context()).QueryContext(r.Context(), query, args...)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Issues query failed", err.Error())
		return
	}
	defer rows.Close()

	items := []map[string]any{}
	for rows.Next() {
		var id, sourceType, sourceID, title, description, severity, status, owner, due, region, bu string
		_ = rows.Scan(&id, &sourceType, &sourceID, &title, &description, &severity,
			&status, &owner, &due, &region, &bu)
		items = append(items, map[string]any{
			"id":          id,
			"sourceType":  sourceType,
			"sourceId":    sourceID,
			"title":       title,
			"description": description,
			"severity":    severity,
			"status":      status,
			"owner":       owner,
			"dueAt":       due,
			"region":      region,
			"businessUnit": bu,
		})
	}

	writePaginatedResponse(w, r, total, items, opts)
}

func (a *App) queryIssues(ctx context.Context, actor Actor, extraWhere string, extra string) []map[string]any {
	query := `select i.id, i.source_type, i.source_id, i.title, i.description, i.severity, i.status, coalesce(u.name,''), i.due_at::text, i.region, i.business_unit
		from issues i left join users u on u.id=i.owner_id
		where i.tenant_id=$1 and ($2='Global' or i.region=$2) `
	args := []any{actor.TenantID, actor.Region}
	if extraWhere != "" {
		query += extraWhere
		args = append(args, extra)
	}
	query += ` order by i.created_at desc`
	rows, err := a.q(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, sourceType, sourceID, title, description, severity, status, owner, due, region, bu string
		_ = rows.Scan(&id, &sourceType, &sourceID, &title, &description, &severity, &status, &owner, &due, &region, &bu)
		items = append(items, map[string]any{"id": id, "sourceType": sourceType, "sourceId": sourceID, "title": title, "description": description, "severity": severity, "status": status, "owner": owner, "dueAt": due, "region": region, "businessUnit": bu})
	}
	return items
}

func (a *App) handleActionPlans(w http.ResponseWriter, r *http.Request, actor Actor) {
	rows, err := a.q(r.Context()).QueryContext(r.Context(), `select a.id, a.issue_id, a.title, a.description, coalesce(u.name,''), a.status, a.due_at::text
		from action_plans a left join users u on u.id=a.owner_id join issues i on i.id=a.issue_id
		where a.tenant_id=$1 and ($2='Global' or i.region=$2) order by a.created_at desc`, actor.TenantID, actor.Region)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Action plan query failed", err.Error())
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, issueID, title, description, owner, status, due string
		_ = rows.Scan(&id, &issueID, &title, &description, &owner, &status, &due)
		items = append(items, map[string]any{"id": id, "issueId": issueID, "title": title, "description": description, "owner": owner, "status": status, "dueAt": due})
	}
	writeJSON(w, http.StatusOK, items, nil)
}

func (a *App) handleEvents(w http.ResponseWriter, r *http.Request, actor Actor) {
	rows, err := a.q(r.Context()).QueryContext(r.Context(), `select e.id, e.event_type, e.aggregate_type, e.aggregate_id, coalesce(u.name,e.actor_id), e.payload, e.occurred_at::text
		from events e left join users u on u.id=e.actor_id
		where e.tenant_id=$1 order by e.occurred_at desc limit 100`, actor.TenantID)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Event query failed", err.Error())
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, eventType, aggregateType, aggregateID, actorName, occurred string
		var raw []byte
		_ = rows.Scan(&id, &eventType, &aggregateType, &aggregateID, &actorName, &raw, &occurred)
		var payload map[string]any
		_ = json.Unmarshal(raw, &payload)
		items = append(items, map[string]any{"id": id, "eventType": eventType, "aggregateType": aggregateType, "aggregateId": aggregateID, "actor": actorName, "payload": payload, "occurredAt": occurred})
	}
	writeJSON(w, http.StatusOK, items, nil)
}

func (a *App) handleDemoReset(w http.ResponseWriter, r *http.Request, actor Actor) {
	if actor.Role != "System Administrator" && actor.Role != "Administrator" {
		writeProblem(w, http.StatusForbidden, "Access denied", "Only an administrator can reset the demo.")
		return
	}
	if err := a.ResetDemo(r.Context()); err != nil {
		writeProblem(w, http.StatusInternalServerError, "Demo reset failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "Vendor Payment Management demo dataset restored"}, nil)
}

func singleValue(db *sql.DB, query string, args ...any) string {
	var value string
	if err := db.QueryRow(query, args...).Scan(&value); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return ""
	}
	return value
}
