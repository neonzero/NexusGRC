package platform

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

func (a *App) ResetDemo(ctx context.Context) error {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `truncate table outbox_events, policy_decisions, events, action_plans, issues, findings, audit_tests, audit_engagements, rcsa_assessments, evidence, relationships, obligations, controls, risks, processes, users, tenants restart identity cascade`); err != nil {
		return err
	}

	statements := []string{
		`insert into tenants(id, name, status) values('ten-demo','NexusGRC Demo Bank','Active'),('ten-red','Redstone Assurance','Active')`,
		`insert into users(id, tenant_id, name, email, role, persona, region, business_unit) values
		 ('usr-admin','ten-demo','Amina Haddad','admin@nexusgrc.local','System Administrator','Administrator','Global','Enterprise'),
		 ('usr-cro','ten-demo','Omar Rahman','cro@nexusgrc.local','Risk Manager','ERM Lead','Global','Finance'),
		 ('usr-compliance','ten-demo','Leena Farouk','compliance@nexusgrc.local','Compliance Officer','Compliance Officer','Global','Compliance'),
		 ('usr-audit-director','ten-demo','Maya Stone','audit.director@nexusgrc.local','Internal Audit Director','Internal Audit Director','Global','Internal Audit'),
		 ('usr-auditor-a','ten-demo','Yousef Khan','auditor@nexusgrc.local','Auditor','Auditor - Region A','Region A','Internal Audit'),
		 ('usr-owner','ten-demo','Sara Malik','owner@nexusgrc.local','Control Owner','Control Owner','Region A','Finance Operations'),
		 ('usr-exec','ten-demo','Nadia Pierce','executive@nexusgrc.local','Executive Viewer','Executive Viewer','Global','Executive'),
		 ('usr-red-auditor','ten-red','Redstone Auditor','auditor@redstone.local','Auditor','Redstone Auditor','Region B','Audit')`,
		`insert into processes(id, tenant_id, title, owner_id, business_unit, region, status) values
		 ('proc-vendor','ten-demo','Vendor Payment Management','usr-owner','Finance Operations','Region A','Active'),
		 ('proc-red','ten-red','Third Party Payments','usr-red-auditor','Operations','Region B','Active')`,
		`insert into risks(id, tenant_id, process_id, title, description, owner_id, business_unit, region, category, inherent_score, residual_score, exposure, trend, status) values
		 ('risk-duplicate','ten-demo','proc-vendor','Duplicate or fraudulent vendor payments','Vendor invoices may be paid twice or routed through fraudulent approval paths.','usr-cro','Finance Operations','Region A','Fraud Risk',20,12,'Within appetite','Stable','Monitored'),
		 ('risk-red','ten-red','proc-red','Duplicate vendor settlement','Second tenant control record used for isolation checks.','usr-red-auditor','Operations','Region B','Fraud Risk',16,10,'Within appetite','Stable','Monitored')`,
		`insert into controls(id, tenant_id, process_id, title, description, owner_id, business_unit, region, type, frequency, classification, automation, key_control, status, effectiveness, next_review_at) values
		 ('ctrl-duplicate-invoice','ten-demo','proc-vendor','Duplicate invoice detection','Automated matching flags repeated invoice numbers, amounts, bank accounts, and vendor IDs before payment release.','usr-owner','Finance Operations','Region A','Preventive','Daily','Preventive','Automated',true,'Active','Not tested',current_date + interval '30 days'),
		 ('ctrl-sod-review','ten-demo','proc-vendor','Segregation of duties review','Monthly review of vendor setup, invoice approval, and payment release access conflicts.','usr-owner','Finance Operations','Region A','Detective','Monthly','Detective','Manual',true,'Active','Effective',current_date + interval '45 days'),
		 ('ctrl-threshold-approval','ten-demo','proc-vendor','Payment approval threshold','Payments above defined thresholds require independent approval before release.','usr-owner','Finance Operations','Region A','Preventive','Per transaction','Preventive','Manual',true,'Active','Mostly effective',current_date + interval '20 days')`,
		`insert into obligations(id, tenant_id, title, requirement, source, domain, jurisdiction, owner_id, business_unit, region, status, coverage) values
		 ('obl-antifraud','ten-demo','Anti-fraud policy requirement','Payment controls must prevent and detect duplicate or fraudulent disbursements.','Internal Anti-Fraud Policy','Financial Crime','Global','usr-compliance','Compliance','Region A','Mapped','Covered'),
		 ('obl-ifc','ten-demo','Internal financial control requirement','Material payment processes require documented preventive and detective controls.','Internal Financial Control Standard','Finance Controls','Global','usr-compliance','Compliance','Region A','Mapped','Covered'),
		 ('obl-procurement','ten-demo','Procurement policy requirement','Vendor onboarding and payment approvals require segregation of duties.','Procurement Policy','Procurement','Global','usr-compliance','Compliance','Region A','Mapped','Covered'),
		 ('obl-reporting','ten-demo','Regulatory reporting requirement','Confirmed fraud control failures must be escalated and reflected in management reporting.','Regulatory Reporting Manual','Regulatory Reporting','KSA','usr-compliance','Compliance','Region A','Mapped','Covered')`,
		`insert into evidence(id, tenant_id, title, description, file_name, sensitivity, owner_id, region, business_unit, version_label, checksum, status) values
		 ('ev-duplicate-report','ten-demo','Duplicate invoice exception report','Daily exception report generated by the payment monitoring rule engine.','duplicate-invoice-exceptions-april.xlsx','Confidential','usr-owner','Region A','Finance Operations','v1','sha256:demo-evidence','Available')`,
		`insert into rcsa_assessments(id, tenant_id, control_id, assigned_to, reviewer_id, status, rating, due_at) values
		 ('rcsa-duplicate','ten-demo','ctrl-duplicate-invoice','usr-owner','usr-cro','Assigned','Not submitted',current_date + interval '7 days')`,
		`insert into audit_engagements(id, tenant_id, title, scope, owner_id, status, risk_based_reason, starts_at, ends_at, region, business_unit) values
		 ('eng-vendor','ten-demo','Vendor Payment Controls Review','Risk-based review of duplicate invoice detection, payment approvals, and segregation of duties.','usr-audit-director','Recommended','Elevated residual payment fraud risk and partially effective duplicate invoice detection.',current_date + interval '14 days',current_date + interval '28 days','Region A','Internal Audit')`,
		`insert into audit_tests(id, tenant_id, engagement_id, control_id, title, procedure, requested_evidence, result, conclusion, status, owner_id, region, business_unit) values
		 ('test-duplicate','ten-demo','eng-vendor','ctrl-duplicate-invoice','Test duplicate invoice detection','Inspect sampled duplicate invoice alerts and verify timely investigation, disposition, and blocked payment handling.','Duplicate invoice exception report and remediation notes.','Not performed','Pending','Ready','usr-auditor-a','Region A','Internal Audit')`,
		`insert into findings(id, tenant_id, audit_test_id, control_id, risk_id, obligation_id, title, description, severity, status, owner_id, region, business_unit) values
		 ('fnd-region-b','ten-demo',null,'ctrl-duplicate-invoice','risk-duplicate','obl-antifraud','Restricted Region B finding','Seeded ABAC denial scenario for regional visibility testing.','High','Open','usr-audit-director','Region B','Internal Audit')`,
		`insert into tasks(id, tenant_id, object_type, object_id, title, description, assignee_id, priority, status, due_at) values
		 ('task-rcsa','ten-demo','RCSA','rcsa-duplicate','Complete RCSA for duplicate invoice detection','Rate the operating effectiveness of the duplicate invoice detection control and attach supporting evidence.','usr-owner','High','Open',current_date + interval '7 days'),
		 ('task-audit-test','ten-demo','AuditTest','test-duplicate','Perform duplicate invoice control test','Use reusable evidence and document the control test result.','usr-auditor-a','High','Open',current_date + interval '20 days')`,
	}
	for _, stmt := range statements {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	rels := []struct {
		id, srcType, srcID, tgtType, tgtID, relType string
		meta                                        map[string]any
	}{
		{"rel-risk-ctrl-dup", "Risk", "risk-duplicate", "Control", "ctrl-duplicate-invoice", "MitigatedBy", map[string]any{"coverage": "Primary", "confidence": "Medium"}},
		{"rel-risk-ctrl-sod", "Risk", "risk-duplicate", "Control", "ctrl-sod-review", "MitigatedBy", map[string]any{"coverage": "Supporting", "confidence": "High"}},
		{"rel-risk-ctrl-threshold", "Risk", "risk-duplicate", "Control", "ctrl-threshold-approval", "MitigatedBy", map[string]any{"coverage": "Supporting", "confidence": "Medium"}},
		{"rel-ctrl-obl-antifraud", "Control", "ctrl-duplicate-invoice", "Obligation", "obl-antifraud", "Satisfies", map[string]any{"mappingStatus": "Approved"}},
		{"rel-ctrl-obl-ifc", "Control", "ctrl-duplicate-invoice", "Obligation", "obl-ifc", "Satisfies", map[string]any{"mappingStatus": "Approved"}},
		{"rel-sod-obl-procurement", "Control", "ctrl-sod-review", "Obligation", "obl-procurement", "Satisfies", map[string]any{"mappingStatus": "Approved"}},
		{"rel-threshold-obl-reporting", "Control", "ctrl-threshold-approval", "Obligation", "obl-reporting", "Satisfies", map[string]any{"mappingStatus": "Approved"}},
		{"rel-ev-ctrl", "Evidence", "ev-duplicate-report", "Control", "ctrl-duplicate-invoice", "Supports", map[string]any{"reuse": "Available"}},
		{"rel-test-ctrl", "AuditTest", "test-duplicate", "Control", "ctrl-duplicate-invoice", "Tests", map[string]any{"sample": "April duplicate invoice alerts"}},
	}
	for _, rel := range rels {
		body, _ := json.Marshal(rel.meta)
		if _, err := tx.ExecContext(ctx, `insert into relationships(id, tenant_id, source_type, source_id, target_type, target_id, relationship_type, status, metadata, approved_by, approved_at)
			values($1,'ten-demo',$2,$3,$4,$5,$6,'Active',$7,'usr-compliance',now())`, rel.id, rel.srcType, rel.srcID, rel.tgtType, rel.tgtID, rel.relType, body); err != nil {
			return err
		}
	}

	if err := a.insertSystemEvent(ctx, tx, "DemoDataLoaded", "Demo", "vendor-payment-management", map[string]any{"scenario": "Vendor Payment Management", "loadedAt": time.Now().UTC()}); err != nil {
		return err
	}
	return tx.Commit()
}

func txOrDB(ctx context.Context, db *sql.DB) (*sql.Tx, error) {
	return db.BeginTx(ctx, nil)
}
