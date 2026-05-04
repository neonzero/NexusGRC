package platform

import (
	"context"
	"encoding/json"
	"net/http"
)

// handleRiskDashboard provides risk-specific metrics and analytics
func (a *App) handleRiskDashboard(w http.ResponseWriter, r *http.Request, actor Actor) {
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Dashboard failed", err.Error())
		return
	}
	defer tx.Rollback()

	if err := a.authorize(r.Context(), tx, actor, "view_dashboard", "RiskDashboard", "risk", "", "", ""); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "Dashboard access denied.")
		return
	}

	var totalRisks, elevatedRisks, criticalRisks, monitoredRisks int
	_ = tx.QueryRowContext(r.Context(),
		`SELECT COUNT(*),
		        COUNT(*) FILTER (WHERE exposure='Above appetite'),
		        COUNT(*) FILTER (WHERE residual_score >= 20),
		        COUNT(*) FILTER (WHERE status='Monitored')
		 FROM risks
		 WHERE tenant_id=$1 AND deleted_at IS NULL
		 AND (valid_from IS NULL OR valid_from <= NOW())
		 AND (valid_to IS NULL OR valid_to >= NOW())`,
		actor.TenantID).Scan(&totalRisks, &elevatedRisks, &criticalRisks, &monitoredRisks)

	var avgResidualScore float64
	_ = tx.QueryRowContext(r.Context(),
		`SELECT COALESCE(AVG(residual_score), 0)
		 FROM risks
		 WHERE tenant_id=$1 AND deleted_at IS NULL
		 AND (valid_from IS NULL OR valid_from <= NOW())
		 AND (valid_to IS NULL OR valid_to >= NOW())`,
		actor.TenantID).Scan(&avgResidualScore)

	// Risk by category
	categoryRows, _ := tx.QueryContext(r.Context(),
		`SELECT category, COUNT(*), AVG(residual_score)
		 FROM risks
		 WHERE tenant_id=$1 AND deleted_at IS NULL
		 AND (valid_from IS NULL OR valid_from <= NOW())
		 AND (valid_to IS NULL OR valid_to >= NOW())
		 GROUP BY category
		 ORDER BY COUNT(*) DESC`,
		actor.TenantID)
	defer categoryRows.Close()

	var risksByCategory []map[string]any
	for categoryRows.Next() {
		var category string
		var count int
		var avgScore float64
		if categoryRows.Scan(&category, &count, &avgScore) == nil {
			risksByCategory = append(risksByCategory, map[string]any{
				"category":    category,
				"count":       count,
				"avgScore":    avgScore,
			})
		}
	}

	// Top risks needing attention
	topRisks := a.listRisks(r.Context(), actor)

	writeJSON(w, http.StatusOK, map[string]any{
		"kpis": []map[string]any{
			{"label": "Total Risks", "value": totalRisks, "tone": "neutral"},
			{"label": "Above Appetite", "value": elevatedRisks, "tone": "danger"},
			{"label": "Critical Score", "value": criticalRisks, "tone": "danger"},
			{"label": "Being Monitored", "value": monitoredRisks, "tone": "neutral"},
			{"label": "Avg Residual Score", "value": int(avgResidualScore), "tone": "warning"},
		},
		"risksByCategory": risksByCategory,
		"topRisks":       topRisks,
		"scenario":       "Risk Management",
	}, nil)
}

// handleComplianceDashboard provides compliance obligation metrics
func (a *App) handleComplianceDashboard(w http.ResponseWriter, r *http.Request, actor Actor) {
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Dashboard failed", err.Error())
		return
	}
	defer tx.Rollback()

	if err := a.authorize(r.Context(), tx, actor, "view_dashboard", "ComplianceDashboard", "compliance", "", "", ""); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "Dashboard access denied.")
		return
	}

	var totalObligations, coveredObligations, atRiskObligations, gapObligations int
	_ = tx.QueryRowContext(r.Context(),
		`SELECT COUNT(*),
		        COUNT(*) FILTER (WHERE coverage='Covered'),
		        COUNT(*) FILTER (WHERE coverage='At risk'),
		        COUNT(*) FILTER (WHERE coverage='Gap')
		 FROM obligations
		 WHERE tenant_id=$1 AND deleted_at IS NULL
		 AND (valid_from IS NULL OR valid_from <= NOW())
		 AND (valid_to IS NULL OR valid_to >= NOW())`,
		actor.TenantID).Scan(&totalObligations, &coveredObligations, &atRiskObligations, &gapObligations)

	// Compliance by domain
	domainRows, _ := tx.QueryContext(r.Context(),
		`SELECT domain,
		        COUNT(*),
		        COUNT(*) FILTER (WHERE coverage='Covered'),
		        COUNT(*) FILTER (WHERE coverage='At risk' OR coverage='Gap')
		 FROM obligations
		 WHERE tenant_id=$1 AND deleted_at IS NULL
		 AND (valid_from IS NULL OR valid_from <= NOW())
		 AND (valid_to IS NULL OR valid_to >= NOW())
		 GROUP BY domain
		 ORDER BY COUNT(*) DESC`,
		actor.TenantID)
	defer domainRows.Close()

	var complianceByDomain []map[string]any
	for domainRows.Next() {
		var domain string
		var total, covered, atRisk int
		if domainRows.Scan(&domain, &total, &covered, &atRisk) == nil {
			complianceByDomain = append(complianceByDomain, map[string]any{
				"domain":  domain,
				"total":   total,
				"covered": covered,
				"atRisk":  atRisk,
			})
		}
	}

	obligations := a.queryObligations(r.Context(), actor, "", "")

	writeJSON(w, http.StatusOK, map[string]any{
		"kpis": []map[string]any{
			{"label": "Total Obligations", "value": totalObligations, "tone": "neutral"},
			{"label": "Covered", "value": coveredObligations, "tone": "ok"},
			{"label": "At Risk", "value": atRiskObligations, "tone": "warning"},
			{"label": "Gaps Identified", "value": gapObligations, "tone": "danger"},
		},
		"complianceByDomain": complianceByDomain,
		"obligations":        obligations,
		"scenario":           "Compliance Management",
	}, nil)
}

// handleAuditDashboard provides audit testing and findings metrics
func (a *App) handleAuditDashboard(w http.ResponseWriter, r *http.Request, actor Actor) {
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Dashboard failed", err.Error())
		return
	}
	defer tx.Rollback()

	if err := a.authorize(r.Context(), tx, actor, "view_dashboard", "AuditDashboard", "audit", "", "", ""); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "Dashboard access denied.")
		return
	}

	var totalTests, passedTests, failedTests, pendingTests int
	_ = tx.QueryRowContext(r.Context(),
		`SELECT COUNT(*),
		        COUNT(*) FILTER (WHERE result='Passed'),
		        COUNT(*) FILTER (WHERE result='Failed'),
		        COUNT(*) FILTER (WHERE status='Pending')
		 FROM audit_tests
		 WHERE tenant_id=$1`,
		actor.TenantID).Scan(&totalTests, &passedTests, &failedTests, &pendingTests)

	var totalFindings, openFindings, highSeverityFindings int
	_ = tx.QueryRowContext(r.Context(),
		`SELECT COUNT(*),
		        COUNT(*) FILTER (WHERE status='Open'),
		        COUNT(*) FILTER (WHERE severity='High' AND status='Open')
		 FROM findings
		 WHERE tenant_id=$1`,
		actor.TenantID).Scan(&totalFindings, &openFindings, &highSeverityFindings)

	// Get audit tests and findings
	auditTestsRows, _ := tx.QueryContext(r.Context(),
		`SELECT t.id, t.title, t.procedure, t.result, t.status, t.region, c.title
		 FROM audit_tests t
		 JOIN controls c ON c.id=t.control_id
		 WHERE t.tenant_id=$1
		 ORDER BY t.created_at DESC`,
		actor.TenantID)
	defer auditTestsRows.Close()

	var auditTests []map[string]any
	for auditTestsRows.Next() {
		var id, title, procedure, result, status, region, control string
		_ = auditTestsRows.Scan(&id, &title, &procedure, &result, &status, &region, &control)
		auditTests = append(auditTests, map[string]any{
			"id":         id,
			"title":      title,
			"procedure":  procedure,
			"result":     result,
			"status":     status,
			"region":     region,
			"control":    control,
		})
	}

	findings := a.queryFindings(r.Context(), actor, "", "")

	writeJSON(w, http.StatusOK, map[string]any{
		"kpis": []map[string]any{
			{"label": "Total Tests", "value": totalTests, "tone": "neutral"},
			{"label": "Passed", "value": passedTests, "tone": "ok"},
			{"label": "Failed", "value": failedTests, "tone": "danger"},
			{"label": "Pending", "value": pendingTests, "tone": "warning"},
			{"label": "Open Findings", "value": openFindings, "tone": "warning"},
			{"label": "High Severity", "value": highSeverityFindings, "tone": "danger"},
		},
		"auditTests": auditTests,
		"findings":   findings,
		"scenario":   "Audit Testing",
	}, nil)
}

// handleControlDashboard provides control health and testing metrics
func (a *App) handleControlDashboard(w http.ResponseWriter, r *http.Request, actor Actor) {
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Dashboard failed", err.Error())
		return
	}
	defer tx.Rollback()

	if err := a.authorize(r.Context(), tx, actor, "view_dashboard", "ControlDashboard", "control", "", "", ""); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "Dashboard access denied.")
		return
	}

	var totalControls, keyControls, effectiveControls, weakControls int
	_ = tx.QueryRowContext(r.Context(),
		`SELECT COUNT(*),
		        COUNT(*) FILTER (WHERE key_control=true),
		        COUNT(*) FILTER (WHERE effectiveness='Mostly effective' OR effectiveness='Fully effective'),
		        COUNT(*) FILTER (WHERE effectiveness='Partially effective' OR effectiveness='Ineffective' OR effectiveness='Not tested')
		 FROM controls
		 WHERE tenant_id=$1 AND deleted_at IS NULL
		 AND (valid_from IS NULL OR valid_from <= NOW())
		 AND (valid_to IS NULL OR valid_to >= NOW())`,
		actor.TenantID).Scan(&totalControls, &keyControls, &effectiveControls, &weakControls)

	// Control effectiveness distribution
	effectivenessRows, _ := tx.QueryContext(r.Context(),
		`SELECT effectiveness, COUNT(*)
		 FROM controls
		 WHERE tenant_id=$1 AND deleted_at IS NULL
		 AND (valid_from IS NULL OR valid_from <= NOW())
		 AND (valid_to IS NULL OR valid_to >= NOW())
		 GROUP BY effectiveness
		 ORDER BY COUNT(*) DESC`,
		actor.TenantID)
	defer effectivenessRows.Close()

	var effectivenessDistribution []map[string]any
	for effectivenessRows.Next() {
		var effectiveness string
		var count int
		if effectivenessRows.Scan(&effectiveness, &count) == nil {
			effectivenessDistribution = append(effectivenessDistribution, map[string]any{
				"effectiveness": effectiveness,
				"count":         count,
			})
		}
	}

	controls := a.listControls(r.Context(), actor)

	writeJSON(w, http.StatusOK, map[string]any{
		"kpis": []map[string]any{
			{"label": "Total Controls", "value": totalControls, "tone": "neutral"},
			{"label": "Key Controls", "value": keyControls, "tone": "neutral"},
			{"label": "Effective", "value": effectiveControls, "tone": "ok"},
			{"label": "Need Attention", "value": weakControls, "tone": "danger"},
		},
		"effectivenessDistribution": effectivenessDistribution,
		"controls":                 controls,
		"scenario":                 "Control Management",
	}, nil)
}