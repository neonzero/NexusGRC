package platform

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

type createRiskRequest struct {
	Title         string `json:"title"`
	Description   string `json:"description"`
	Category      string `json:"category"`
	InherentScore int    `json:"inherentScore"`
	ResidualScore int    `json:"residualScore"`
}

type createControlRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Frequency   string `json:"frequency"`
	Automation  string `json:"automation"`
}

type createObligationRequest struct {
	Title        string `json:"title"`
	Requirement  string `json:"requirement"`
	Source       string `json:"source"`
	Domain       string `json:"domain"`
	Jurisdiction string `json:"jurisdiction"`
}

type createRelationshipRequest struct {
	SourceType       string         `json:"sourceType"`
	SourceID         string         `json:"sourceId"`
	TargetType       string         `json:"targetType"`
	TargetID         string         `json:"targetId"`
	RelationshipType string         `json:"relationshipType"`
	Metadata         map[string]any `json:"metadata"`
}

type createEvidenceRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	FileName    string `json:"fileName"`
	Sensitivity string `json:"sensitivity"`
}

type createAuditEngagementRequest struct {
	Title           string `json:"title"`
	Scope           string `json:"scope"`
	RiskBasedReason string `json:"riskBasedReason"`
}

type createAuditTestRequest struct {
	EngagementID      string `json:"engagementId"`
	ControlID         string `json:"controlId"`
	Title             string `json:"title"`
	Procedure         string `json:"procedure"`
	RequestedEvidence string `json:"requestedEvidence"`
}

type statusRequest struct {
	Status string `json:"status"`
}

func (a *App) handleCreateRisk(w http.ResponseWriter, r *http.Request, actor Actor) {
	var req createRiskRequest
	if !decodeBody(w, r, &req) {
		return
	}
	req.Title = fallback(req.Title, "New risk")
	req.Description = fallback(req.Description, "Risk created during MVP testing.")
	req.Category = fallback(req.Category, "Operational Risk")
	if req.InherentScore == 0 {
		req.InherentScore = 12
	}
	if req.ResidualScore == 0 {
		req.ResidualScore = 8
	}
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Create risk failed", err.Error())
		return
	}
	defer tx.Rollback()
	if err := a.authorize(r.Context(), tx, actor, "create_risk", "Risk", "", actor.Region, actor.ID, "Internal"); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot create risks.")
		return
	}
	id := newID("risk")
	region := nonGlobalRegion(actor.Region)
	_, err = tx.ExecContext(r.Context(), `insert into risks(id, tenant_id, process_id, title, description, owner_id, business_unit, region, category, inherent_score, residual_score, exposure, trend, status)
		values($1,$2,'proc-vendor',$3,$4,$5,$6,$7,$8,$9,$10,'Within appetite','Stable','Draft')`,
		id, actor.TenantID, req.Title, req.Description, actor.ID, actor.BusinessUnit, region, req.Category, req.InherentScore, req.ResidualScore)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Create risk failed", err.Error())
		return
	}
	_ = a.insertEvent(r.Context(), tx, actor, "RiskCreated", "Risk", id, map[string]any{"title": req.Title})
	if err := tx.Commit(); err != nil {
		writeProblem(w, http.StatusInternalServerError, "Create risk commit failed", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "message": "Risk created"}, nil)
}

func (a *App) handleUpdateRisk(w http.ResponseWriter, r *http.Request, actor Actor) {
	var req statusRequest
	if !decodeBody(w, r, &req) {
		return
	}
	id := r.PathValue("id")
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Update risk failed", err.Error())
		return
	}
	defer tx.Rollback()
	var region string
	if err := tx.QueryRowContext(r.Context(), `select region from risks where tenant_id=$1 and id=$2 and deleted_at is null and (valid_from is null or valid_from <= now()) and (valid_to is null or valid_to >= now())`, actor.TenantID, id).Scan(&region); err != nil {
		writeProblem(w, http.StatusNotFound, "Risk not found", "Risk is not visible.")
		return
	}
	if err := a.authorize(r.Context(), tx, actor, "update_risk", "Risk", id, region, "", "Internal"); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot update risks.")
		return
	}
	status := fallback(req.Status, "Monitored")
	_, err = tx.ExecContext(r.Context(), `update risks set status=$3, updated_at=now(), version=version+1 where tenant_id=$1 and id=$2 and deleted_at is null`, actor.TenantID, id, status)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Update risk failed", err.Error())
		return
	}
	_ = a.insertEvent(r.Context(), tx, actor, "RiskUpdated", "Risk", id, map[string]any{"status": status})
	_ = tx.Commit()
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "message": "Risk updated"}, nil)
}

func (a *App) handleCreateControl(w http.ResponseWriter, r *http.Request, actor Actor) {
	var req createControlRequest
	if !decodeBody(w, r, &req) {
		return
	}
	req.Title = fallback(req.Title, "New control")
	req.Description = fallback(req.Description, "Control created during MVP testing.")
	req.Type = fallback(req.Type, "Preventive")
	req.Frequency = fallback(req.Frequency, "Monthly")
	req.Automation = fallback(req.Automation, "Manual")
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Create control failed", err.Error())
		return
	}
	defer tx.Rollback()
	if err := a.authorize(r.Context(), tx, actor, "create_control", "Control", "", actor.Region, actor.ID, "Internal"); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot create controls.")
		return
	}
	id := newID("ctrl")
	region := nonGlobalRegion(actor.Region)
	_, err = tx.ExecContext(r.Context(), `insert into controls(id, tenant_id, process_id, title, description, owner_id, business_unit, region, type, frequency, classification, automation, key_control, status, effectiveness, next_review_at)
		values($1,$2,'proc-vendor',$3,$4,$5,$6,$7,$8,$9,$8,$10,true,'Draft','Not tested',current_date + interval '60 days')`,
		id, actor.TenantID, req.Title, req.Description, actor.ID, actor.BusinessUnit, region, req.Type, req.Frequency, req.Automation)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Create control failed", err.Error())
		return
	}
	_ = a.insertEvent(r.Context(), tx, actor, "ControlCreated", "Control", id, map[string]any{"title": req.Title})
	_ = tx.Commit()
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "message": "Control created"}, nil)
}

func (a *App) handleUpdateControl(w http.ResponseWriter, r *http.Request, actor Actor) {
	var req struct {
		Status        string `json:"status"`
		Effectiveness string `json:"effectiveness"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	id := r.PathValue("id")
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Update control failed", err.Error())
		return
	}
	defer tx.Rollback()
	var region, owner string
	if err := tx.QueryRowContext(r.Context(), `select region, owner_id from controls where tenant_id=$1 and id=$2 and deleted_at is null and (valid_from is null or valid_from <= now()) and (valid_to is null or valid_to >= now())`, actor.TenantID, id).Scan(&region, &owner); err != nil {
		writeProblem(w, http.StatusNotFound, "Control not found", "Control is not visible.")
		return
	}
	if err := a.authorize(r.Context(), tx, actor, "update_control", "Control", id, region, owner, "Internal"); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot update controls.")
		return
	}
	status := fallback(req.Status, "Active")
	effectiveness := fallback(req.Effectiveness, "Mostly effective")
	_, err = tx.ExecContext(r.Context(), `update controls set status=$3, effectiveness=$4, updated_at=now(), version=version+1 where tenant_id=$1 and id=$2 and deleted_at is null`, actor.TenantID, id, status, effectiveness)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Update control failed", err.Error())
		return
	}
	_ = a.insertEvent(r.Context(), tx, actor, "ControlUpdated", "Control", id, map[string]any{"status": status, "effectiveness": effectiveness})
	_ = tx.Commit()
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "message": "Control updated"}, nil)
}

func (a *App) handleCreateObligation(w http.ResponseWriter, r *http.Request, actor Actor) {
	var req createObligationRequest
	if !decodeBody(w, r, &req) {
		return
	}
	req.Title = fallback(req.Title, "New obligation")
	req.Requirement = fallback(req.Requirement, "Requirement created during MVP testing.")
	req.Source = fallback(req.Source, "Internal Policy")
	req.Domain = fallback(req.Domain, "Compliance")
	req.Jurisdiction = fallback(req.Jurisdiction, "Global")
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Create obligation failed", err.Error())
		return
	}
	defer tx.Rollback()
	if err := a.authorize(r.Context(), tx, actor, "create_obligation", "Obligation", "", actor.Region, actor.ID, "Internal"); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot create obligations.")
		return
	}
	id := newID("obl")
	region := nonGlobalRegion(actor.Region)
	_, err = tx.ExecContext(r.Context(), `insert into obligations(id, tenant_id, title, requirement, source, domain, jurisdiction, owner_id, business_unit, region, status, coverage)
		values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,'Draft','Unmapped')`,
		id, actor.TenantID, req.Title, req.Requirement, req.Source, req.Domain, req.Jurisdiction, actor.ID, actor.BusinessUnit, region)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Create obligation failed", err.Error())
		return
	}
	_ = a.insertEvent(r.Context(), tx, actor, "ObligationCreated", "Obligation", id, map[string]any{"title": req.Title})
	_ = tx.Commit()
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "message": "Obligation created"}, nil)
}

func (a *App) handleUpdateObligation(w http.ResponseWriter, r *http.Request, actor Actor) {
	var req struct {
		Status   string `json:"status"`
		Coverage string `json:"coverage"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	id := r.PathValue("id")
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Update obligation failed", err.Error())
		return
	}
	defer tx.Rollback()
	var region string
	if err := tx.QueryRowContext(r.Context(), `select region from obligations where tenant_id=$1 and id=$2 and deleted_at is null and (valid_from is null or valid_from <= now()) and (valid_to is null or valid_to >= now())`, actor.TenantID, id).Scan(&region); err != nil {
		writeProblem(w, http.StatusNotFound, "Obligation not found", "Obligation is not visible.")
		return
	}
	if err := a.authorize(r.Context(), tx, actor, "update_obligation", "Obligation", id, region, "", "Internal"); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot update obligations.")
		return
	}
	status := fallback(req.Status, "Mapped")
	coverage := fallback(req.Coverage, "Covered")
	_, err = tx.ExecContext(r.Context(), `update obligations set status=$3, coverage=$4, updated_at=now(), version=version+1 where tenant_id=$1 and id=$2 and deleted_at is null`, actor.TenantID, id, status, coverage)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Update obligation failed", err.Error())
		return
	}
	_ = a.insertEvent(r.Context(), tx, actor, "ObligationUpdated", "Obligation", id, map[string]any{"status": status, "coverage": coverage})
	_ = tx.Commit()
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "message": "Obligation updated"}, nil)
}

func (a *App) handleCreateRelationship(w http.ResponseWriter, r *http.Request, actor Actor) {
	var req createRelationshipRequest
	if !decodeBody(w, r, &req) {
		return
	}
	req.SourceType = fallback(req.SourceType, "Control")
	req.SourceID = fallback(req.SourceID, "ctrl-duplicate-invoice")
	req.TargetType = fallback(req.TargetType, "Risk")
	req.TargetID = fallback(req.TargetID, "risk-duplicate")
	req.RelationshipType = fallback(req.RelationshipType, "RelatesTo")
	if req.Metadata == nil {
		req.Metadata = map[string]any{"createdFrom": "mvp-workbench"}
	}
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Create relationship failed", err.Error())
		return
	}
	defer tx.Rollback()
	if err := a.authorize(r.Context(), tx, actor, "create_relationship", "Relationship", "", "", "", "Internal"); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot create relationships.")
		return
	}
	id := newID("rel")
	raw, _ := json.Marshal(req.Metadata)
	_, err = tx.ExecContext(r.Context(), `insert into relationships(id, tenant_id, source_type, source_id, target_type, target_id, relationship_type, status, metadata)
		values($1,$2,$3,$4,$5,$6,$7,'Pending',$8)`, id, actor.TenantID, req.SourceType, req.SourceID, req.TargetType, req.TargetID, req.RelationshipType, raw)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Create relationship failed", err.Error())
		return
	}
	_ = a.insertEvent(r.Context(), tx, actor, "RelationshipCreated", "Relationship", id, map[string]any{"sourceType": req.SourceType, "targetType": req.TargetType, "relationshipType": req.RelationshipType})
	_ = tx.Commit()
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "message": "Relationship created pending approval"}, nil)
}

func (a *App) handleApproveRelationship(w http.ResponseWriter, r *http.Request, actor Actor) {
	id := r.PathValue("id")
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Approve relationship failed", err.Error())
		return
	}
	defer tx.Rollback()
	if err := a.authorize(r.Context(), tx, actor, "approve_relationship", "Relationship", id, "", "", "Internal"); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot approve relationships.")
		return
	}
	var sourceType, sourceID, targetType, targetID, relationshipType string
	if err := tx.QueryRowContext(r.Context(), `select source_type, source_id, target_type, target_id, relationship_type from relationships where tenant_id=$1 and id=$2`, actor.TenantID, id).
		Scan(&sourceType, &sourceID, &targetType, &targetID, &relationshipType); err != nil {
		writeProblem(w, http.StatusNotFound, "Relationship not found", "Relationship is not visible.")
		return
	}
	var duplicateActive int
	_ = tx.QueryRowContext(r.Context(), `select count(*) from relationships where tenant_id=$1 and id<>$2 and source_type=$3 and source_id=$4 and target_type=$5 and target_id=$6 and relationship_type=$7 and status='Active'`,
		actor.TenantID, id, sourceType, sourceID, targetType, targetID, relationshipType).Scan(&duplicateActive)
	if duplicateActive > 0 {
		_, _ = tx.ExecContext(r.Context(), `update relationships set status='Retired', approved_by=$3, approved_at=now(), version=version+1 where tenant_id=$1 and id=$2`, actor.TenantID, id, actor.ID)
		_ = a.insertEvent(r.Context(), tx, actor, "RelationshipApproved", "Relationship", id, map[string]any{"approvedBy": actor.ID, "idempotent": true})
		_ = tx.Commit()
		writeJSON(w, http.StatusOK, map[string]any{"id": id, "message": "Relationship approved; duplicate active mapping already existed"}, nil)
		return
	}
	result, err := tx.ExecContext(r.Context(), `update relationships set status='Active', approved_by=$3, approved_at=now(), version=version+1 where tenant_id=$1 and id=$2`, actor.TenantID, id, actor.ID)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Approve relationship failed", err.Error())
		return
	}
	changed, _ := result.RowsAffected()
	if changed == 0 {
		writeProblem(w, http.StatusNotFound, "Relationship not found", "Relationship is not visible.")
		return
	}
	_ = a.insertEvent(r.Context(), tx, actor, "RelationshipApproved", "Relationship", id, map[string]any{"approvedBy": actor.ID})
	_ = tx.Commit()
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "message": "Relationship approved"}, nil)
}

func (a *App) handleCreateEvidence(w http.ResponseWriter, r *http.Request, actor Actor) {
	var req createEvidenceRequest
	if !decodeBody(w, r, &req) {
		return
	}
	req.Title = fallback(req.Title, "New evidence")
	req.Description = fallback(req.Description, "Evidence metadata created during MVP testing.")
	req.FileName = fallback(req.FileName, "evidence-note.pdf")
	req.Sensitivity = fallback(req.Sensitivity, "Internal")
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Create evidence failed", err.Error())
		return
	}
	defer tx.Rollback()
	if err := a.authorize(r.Context(), tx, actor, "create_evidence", "Evidence", "", actor.Region, actor.ID, req.Sensitivity); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot create evidence.")
		return
	}
	id := newID("ev")
	region := nonGlobalRegion(actor.Region)
	_, err = tx.ExecContext(r.Context(), `insert into evidence(id, tenant_id, title, description, file_name, sensitivity, owner_id, region, business_unit, version_label, checksum, status)
		values($1,$2,$3,$4,$5,$6,$7,$8,$9,'v1',$10,'Available')`, id, actor.TenantID, req.Title, req.Description, req.FileName, req.Sensitivity, actor.ID, region, actor.BusinessUnit, "sha256:"+id)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Create evidence failed", err.Error())
		return
	}
	_ = a.insertEvent(r.Context(), tx, actor, "EvidenceMetadataCreated", "Evidence", id, map[string]any{"fileName": req.FileName, "sensitivity": req.Sensitivity})
	_ = tx.Commit()
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "message": "Evidence metadata created"}, nil)
}

func (a *App) handleRCSAList(w http.ResponseWriter, r *http.Request, actor Actor) {
	rows, err := a.q(r.Context()).QueryContext(r.Context(), `select r.id, c.title, coalesce(u.name,''), r.status, r.rating, r.due_at::text
		from rcsa_assessments r join controls c on c.id=r.control_id left join users u on u.id=r.assigned_to
		where r.tenant_id=$1 and ($2='Global' or c.region=$2) order by r.due_at`, actor.TenantID, actor.Region)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "RCSA query failed", err.Error())
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, control, assignee, status, rating, due string
		_ = rows.Scan(&id, &control, &assignee, &status, &rating, &due)
		items = append(items, map[string]any{"id": id, "control": control, "assignee": assignee, "status": status, "rating": rating, "dueAt": due})
	}
	writeJSON(w, http.StatusOK, items, nil)
}

func (a *App) handleCreateAuditEngagement(w http.ResponseWriter, r *http.Request, actor Actor) {
	var req createAuditEngagementRequest
	if !decodeBody(w, r, &req) {
		return
	}
	req.Title = fallback(req.Title, "New audit engagement")
	req.Scope = fallback(req.Scope, "Audit engagement created during MVP testing.")
	req.RiskBasedReason = fallback(req.RiskBasedReason, "Risk-based planning from current control and risk state.")
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Create engagement failed", err.Error())
		return
	}
	defer tx.Rollback()
	if err := a.authorize(r.Context(), tx, actor, "create_audit_engagement", "AuditEngagement", "", actor.Region, actor.ID, "Internal"); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot create audit engagements.")
		return
	}
	id := newID("eng")
	region := nonGlobalRegion(actor.Region)
	_, err = tx.ExecContext(r.Context(), `insert into audit_engagements(id, tenant_id, title, scope, owner_id, status, risk_based_reason, starts_at, ends_at, region, business_unit)
		values($1,$2,$3,$4,$5,'Draft',$6,current_date + interval '7 days', current_date + interval '21 days',$7,$8)`,
		id, actor.TenantID, req.Title, req.Scope, actor.ID, req.RiskBasedReason, region, actor.BusinessUnit)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Create engagement failed", err.Error())
		return
	}
	_ = a.insertEvent(r.Context(), tx, actor, "AuditEngagementCreated", "AuditEngagement", id, map[string]any{"title": req.Title})
	_ = tx.Commit()
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "message": "Audit engagement created"}, nil)
}

func (a *App) handleCreateAuditTest(w http.ResponseWriter, r *http.Request, actor Actor) {
	var req createAuditTestRequest
	if !decodeBody(w, r, &req) {
		return
	}
	req.EngagementID = fallback(req.EngagementID, "eng-vendor")
	req.ControlID = fallback(req.ControlID, "ctrl-duplicate-invoice")
	req.Title = fallback(req.Title, "New audit test")
	req.Procedure = fallback(req.Procedure, "Inspect evidence and document a conclusion.")
	req.RequestedEvidence = fallback(req.RequestedEvidence, "Relevant control evidence.")
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Create audit test failed", err.Error())
		return
	}
	defer tx.Rollback()
	if err := a.authorize(r.Context(), tx, actor, "create_audit_test", "AuditTest", "", actor.Region, actor.ID, "Internal"); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot create audit tests.")
		return
	}
	id := newID("test")
	region := nonGlobalRegion(actor.Region)
	_, err = tx.ExecContext(r.Context(), `insert into audit_tests(id, tenant_id, engagement_id, control_id, title, procedure, requested_evidence, result, conclusion, status, owner_id, region, business_unit)
		values($1,$2,$3,$4,$5,$6,$7,'Not performed','Pending','Ready',$8,$9,$10)`,
		id, actor.TenantID, req.EngagementID, req.ControlID, req.Title, req.Procedure, req.RequestedEvidence, actor.ID, region, actor.BusinessUnit)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Create audit test failed", err.Error())
		return
	}
	_, _ = tx.ExecContext(r.Context(), `insert into relationships(id, tenant_id, source_type, source_id, target_type, target_id, relationship_type, status, metadata)
		values($1,$2,'AuditTest',$3,'Control',$4,'Tests','Active','{}')`, newID("rel"), actor.TenantID, id, req.ControlID)
	_ = a.insertEvent(r.Context(), tx, actor, "AuditTestCreated", "AuditTest", id, map[string]any{"controlId": req.ControlID})
	_ = tx.Commit()
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "message": "Audit test created"}, nil)
}

func (a *App) handleUpdateIssue(w http.ResponseWriter, r *http.Request, actor Actor) {
	var req statusRequest
	if !decodeBody(w, r, &req) {
		return
	}
	id := r.PathValue("id")
	status := fallback(req.Status, "Closed")
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Update issue failed", err.Error())
		return
	}
	defer tx.Rollback()
	var region string
	if err := tx.QueryRowContext(r.Context(), `select region from issues where tenant_id=$1 and id=$2`, actor.TenantID, id).Scan(&region); err != nil {
		writeProblem(w, http.StatusNotFound, "Issue not found", "Issue is not visible.")
		return
	}
	if err := a.authorize(r.Context(), tx, actor, "update_issue", "Issue", id, region, "", "Internal"); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot update issues.")
		return
	}
	_, err = tx.ExecContext(r.Context(), `update issues set status=$3, updated_at=now() where tenant_id=$1 and id=$2`, actor.TenantID, id, status)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Update issue failed", err.Error())
		return
	}
	_ = a.insertEvent(r.Context(), tx, actor, "IssueUpdated", "Issue", id, map[string]any{"status": status})
	_ = tx.Commit()
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "message": "Issue updated"}, nil)
}

func (a *App) handleUpdateActionPlan(w http.ResponseWriter, r *http.Request, actor Actor) {
	var req statusRequest
	if !decodeBody(w, r, &req) {
		return
	}
	id := r.PathValue("id")
	status := fallback(req.Status, "Completed")
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Update action failed", err.Error())
		return
	}
	defer tx.Rollback()
	var owner string
	if err := tx.QueryRowContext(r.Context(), `select owner_id from action_plans where tenant_id=$1 and id=$2`, actor.TenantID, id).Scan(&owner); err != nil {
		writeProblem(w, http.StatusNotFound, "Action plan not found", "Action plan is not visible.")
		return
	}
	if err := a.authorize(r.Context(), tx, actor, "update_action_plan", "ActionPlan", id, "", owner, "Internal"); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot update action plans.")
		return
	}
	_, err = tx.ExecContext(r.Context(), `update action_plans set status=$3, updated_at=now() where tenant_id=$1 and id=$2`, actor.TenantID, id, status)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Update action failed", err.Error())
		return
	}
	_ = a.insertEvent(r.Context(), tx, actor, "ActionPlanUpdated", "ActionPlan", id, map[string]any{"status": status})
	_ = tx.Commit()
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "message": "Action plan updated"}, nil)
}

func (a *App) handleCompleteTask(w http.ResponseWriter, r *http.Request, actor Actor) {
	id := r.PathValue("id")
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Complete task failed", err.Error())
		return
	}
	defer tx.Rollback()
	var assignee string
	if err := tx.QueryRowContext(r.Context(), `select assignee_id from tasks where tenant_id=$1 and id=$2`, actor.TenantID, id).Scan(&assignee); err != nil {
		writeProblem(w, http.StatusNotFound, "Task not found", "Task is not visible.")
		return
	}
	if err := a.authorize(r.Context(), tx, actor, "complete_task", "Task", id, "", assignee, "Internal"); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot complete this task.")
		return
	}
	_, err = tx.ExecContext(r.Context(), `update tasks set status='Completed', updated_at=now() where tenant_id=$1 and id=$2`, actor.TenantID, id)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Complete task failed", err.Error())
		return
	}
	_ = a.insertEvent(r.Context(), tx, actor, "TaskCompleted", "Task", id, map[string]any{"assigneeId": assignee})
	_ = tx.Commit()
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "message": "Task completed"}, nil)
}

func (a *App) handlePolicyDecisions(w http.ResponseWriter, r *http.Request, actor Actor) {
	rows, err := a.q(r.Context()).QueryContext(r.Context(), `select p.id, coalesce(u.name,p.actor_id), p.action, p.object_type, p.object_id, p.decision, p.reason, p.created_at::text
		from policy_decisions p left join users u on u.id=p.actor_id where p.tenant_id=$1 order by p.created_at desc limit 100`, actor.TenantID)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Policy decision query failed", err.Error())
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, actorName, action, objectType, objectID, decision, reason, created string
		_ = rows.Scan(&id, &actorName, &action, &objectType, &objectID, &decision, &reason, &created)
		items = append(items, map[string]any{"id": id, "actor": actorName, "action": action, "objectType": objectType, "objectId": objectID, "decision": decision, "reason": reason, "createdAt": created})
	}
	writeJSON(w, http.StatusOK, items, nil)
}

func (a *App) handleImport(w http.ResponseWriter, r *http.Request, actor Actor) {
	importType := r.PathValue("type")
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Import failed", err.Error())
		return
	}
	defer tx.Rollback()
	if err := a.authorize(r.Context(), tx, actor, "import", "Import", importType, "", "", "Internal"); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot import data.")
		return
	}
	id := newID("imp")
	created := []map[string]any{}
	if importType == "controls" {
		controlID := newID("ctrl-import")
		_, err = tx.ExecContext(r.Context(), `insert into controls(id, tenant_id, process_id, title, description, owner_id, business_unit, region, type, frequency, classification, automation, key_control, status, effectiveness, next_review_at)
			values($1,$2,'proc-vendor','Imported vendor bank account change review','Imported control validating vendor bank account changes before payment release.','usr-owner','Finance Operations','Region A','Preventive','Per change','Preventive','Manual',true,'Active','Not tested',current_date + interval '45 days')`,
			controlID, actor.TenantID)
		if err != nil {
			writeProblem(w, http.StatusInternalServerError, "Import failed", err.Error())
			return
		}
		created = append(created, map[string]any{"objectType": "Control", "id": controlID, "title": "Imported vendor bank account change review"})
	}
	summary := map[string]any{"created": created, "preview": []map[string]any{{"row": 1, "status": "valid"}, {"row": 2, "status": "warning", "message": "Duplicate candidate reviewed"}}}
	raw, _ := json.Marshal(summary)
	_, _ = tx.ExecContext(r.Context(), `insert into imports(id, tenant_id, import_type, status, valid_rows, invalid_rows, summary, created_by)
		values($1,$2,$3,'Completed',$4,0,$5,$6)`, id, actor.TenantID, importType, len(created), raw, actor.ID)
	_ = a.insertEvent(r.Context(), tx, actor, "ImportCompleted", "Import", id, map[string]any{"type": importType, "created": len(created)})
	_ = tx.Commit()
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "message": "Import completed", "summary": summary}, nil)
}

func (a *App) handleExport(w http.ResponseWriter, r *http.Request, actor Actor) {
	exportType := r.PathValue("type")
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Export failed", err.Error())
		return
	}
	defer tx.Rollback()
	if err := a.authorize(r.Context(), tx, actor, "export", "Export", exportType, "", "", "Confidential"); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot export data.")
		return
	}
	payload := map[string]any{
		"type":        exportType,
		"generatedBy": actor.Name,
		"risks":       a.listRisks(r.Context(), actor),
		"controls":    a.listControls(r.Context(), actor),
		"obligations": a.queryObligations(r.Context(), actor, "", ""),
	}
	raw, _ := json.Marshal(payload)
	id := newID("exp")
	recordCount := len(payload["risks"].([]Risk)) + len(payload["controls"].([]Control)) + len(payload["obligations"].([]Obligation))
	_, _ = tx.ExecContext(r.Context(), `insert into exports(id, tenant_id, export_type, status, record_count, payload, created_by)
		values($1,$2,$3,'Completed',$4,$5,$6)`, id, actor.TenantID, exportType, recordCount, raw, actor.ID)
	_ = a.insertEvent(r.Context(), tx, actor, "ExportPerformed", "Export", id, map[string]any{"type": exportType, "recordCount": recordCount})
	_ = tx.Commit()
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "message": "Export completed and logged", "recordCount": recordCount, "payload": payload}, nil)
}

func decodeBody(w http.ResponseWriter, r *http.Request, target any) bool {
	if r.Body == nil {
		return true
	}
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		if errors.Is(err, io.EOF) {
			return true
		}
		writeProblem(w, http.StatusBadRequest, "Invalid JSON", err.Error())
		return false
	}
	return true
}

func fallback(value, defaultValue string) string {
	if strings.TrimSpace(value) == "" {
		return defaultValue
	}
	return strings.TrimSpace(value)
}

func nonGlobalRegion(region string) string {
	if region == "" || region == "Global" {
		return "Region A"
	}
	return region
}
