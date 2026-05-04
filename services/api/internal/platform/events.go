package platform

import (
	"context"
	"database/sql"
	"encoding/json"

	"go.uber.org/zap"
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
	rows, err := a.q(ctx).QueryContext(ctx, `select id, tenant_id, event_id from outbox_events where published=false order by created_at limit 25`)
	if err != nil {
		a.logger.Error("relay outbox query failed", zap.Error(err))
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
		tx, err := a.q(ctx).BeginTx(ctx, nil)
		if err != nil {
			a.logger.Warn("relay outbox begin tx failed", zap.Error(err))
			a.markOutboxError(ctx, row.id, err.Error())
			continue
		}
		if _, err := tx.ExecContext(ctx, `insert into event_handler_log(id, tenant_id, event_id, handler_name, processed_at)
			values($1,$2,$3,'audit-ledger-projection',now()) on conflict(event_id, handler_name) do nothing`, newID("ehl"), row.tenantID, row.eventID); err != nil {
			_ = tx.Rollback()
			a.logger.Warn("relay outbox projection failed", zap.Error(err), zap.String("outboxId", row.id))
			a.markOutboxError(ctx, row.id, err.Error())
			continue
		}
		if _, err := tx.ExecContext(ctx, `update outbox_events set published=true, status='published', publish_attempts=publish_attempts+1, published_at=now(), last_error=null where id=$1`, row.id); err != nil {
			_ = tx.Rollback()
			a.logger.Warn("relay outbox mark published failed", zap.Error(err), zap.String("outboxId", row.id))
			a.markOutboxError(ctx, row.id, err.Error())
			continue
		}
		if err := tx.Commit(); err != nil {
			a.logger.Warn("relay outbox commit failed", zap.Error(err))
			a.markOutboxError(ctx, row.id, err.Error())
		}
	}
	a.logger.Info("relay outbox processed", zap.Int("count", len(items)))
}

func (a *App) markOutboxError(ctx context.Context, id, message string) {
	_, err := a.q(ctx).ExecContext(ctx, `update outbox_events
		set publish_attempts=publish_attempts+1,
		    last_error=$2,
		    status=case when publish_attempts + 1 >= 3 then 'failed' else 'pending' end
		where id=$1 and published=false`, id, message)
	if err != nil {
		a.logger.Warn("relay outbox mark error failed", zap.Error(err), zap.String("outboxId", id))
	}
}

func payloadString(payload map[string]any, key string) string {
	if value, ok := payload[key].(string); ok {
		return value
	}
	return ""
}
