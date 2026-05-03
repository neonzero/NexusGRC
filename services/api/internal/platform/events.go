package platform

import (
	"context"
	"database/sql"
	"encoding/json"
)

func (a *App) insertEvent(ctx context.Context, tx txer, actor Actor, eventType, aggregateType, aggregateID string, payload map[string]any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	id := eventID()
	correlation := "demo-correlation"
	if value, ok := payload["correlationId"].(string); ok && value != "" {
		correlation = value
	}
	if _, err := tx.ExecContext(ctx, `insert into events(id, tenant_id, event_type, aggregate_type, aggregate_id, actor_id, actor_role, correlation_id, causation_id, before_hash, after_hash, payload, policy_decision_id, workflow_instance_id, signature, source_ip, occurred_at)
		values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,now())`,
		id, actor.TenantID, eventType, aggregateType, aggregateID, actor.ID, actor.Role, correlation, payloadString(payload, "causationId"), payloadString(payload, "beforeHash"), payloadString(payload, "afterHash"), body, payloadString(payload, "policyDecisionId"), payloadString(payload, "workflowInstanceId"), "mvp-unsigned", payloadString(payload, "sourceIp")); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `insert into outbox_events(id, tenant_id, event_id, published, status, publish_attempts, created_at)
		values($1,$2,$3,false,'pending',0,now())`, newID("outbox"), actor.TenantID, id)
	return err
}

func (a *App) insertSystemEvent(ctx context.Context, tx *sql.Tx, eventType, aggregateType, aggregateID string, payload map[string]any) error {
	actor := Actor{ID: "system", TenantID: "ten-demo", Role: "System Administrator", Region: "Global"}
	return a.insertEvent(ctx, tx, actor, eventType, aggregateType, aggregateID, payload)
}

func (a *App) relayOutbox(ctx context.Context) {
	rows, err := a.db.QueryContext(ctx, `select id, tenant_id, event_id from outbox_events where published=false order by created_at limit 25`)
	if err != nil {
		return
	}
	defer rows.Close()
	type item struct {
		id, tenantID, eventID string
	}
	items := []item{}
	for rows.Next() {
		var row item
		if err := rows.Scan(&row.id, &row.tenantID, &row.eventID); err == nil {
			items = append(items, row)
		}
	}
	for _, row := range items {
		tx, err := a.db.BeginTx(ctx, nil)
		if err != nil {
			continue
		}
		_, _ = tx.ExecContext(ctx, `insert into event_handler_log(id, tenant_id, event_id, handler_name, processed_at)
			values($1,$2,$3,'audit-ledger-projection',now()) on conflict(event_id, handler_name) do nothing`, newID("ehl"), row.tenantID, row.eventID)
		_, _ = tx.ExecContext(ctx, `update outbox_events set published=true, status='published', publish_attempts=publish_attempts+1, published_at=now(), last_error=null where id=$1`, row.id)
		_ = tx.Commit()
	}
}

func payloadString(payload map[string]any, key string) string {
	if value, ok := payload[key].(string); ok {
		return value
	}
	return ""
}
