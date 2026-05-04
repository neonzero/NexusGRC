package platform

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

func (a *App) handlePermissionCheck(w http.ResponseWriter, r *http.Request, actor Actor) {
	action := fallback(r.URL.Query().Get("action"), "read")
	objectType := fallback(r.URL.Query().Get("objectType"), "Object")
	objectID := r.URL.Query().Get("objectId")
	region := r.URL.Query().Get("region")
	ownerID := r.URL.Query().Get("ownerId")
	sensitivity := r.URL.Query().Get("sensitivity")
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Permission check failed", err.Error())
		return
	}
	defer tx.Rollback()
	err = a.authorize(r.Context(), tx, actor, action, objectType, objectID, region, ownerID, sensitivity)
	_ = tx.Commit()
	writeJSON(w, http.StatusOK, map[string]any{"allowed": err == nil, "action": action, "objectType": objectType, "objectId": objectID}, nil)
}

func (a *App) handleObjectTimeline(w http.ResponseWriter, r *http.Request, actor Actor) {
	objectType := r.PathValue("type")
	objectID := r.PathValue("id")
	rows, err := a.q(r.Context()).QueryContext(r.Context(), `select e.id, e.event_type, e.aggregate_type, e.aggregate_id, coalesce(u.name,e.actor_id), e.payload, e.occurred_at::text
		from events e left join users u on u.id=e.actor_id
		where e.tenant_id=$1 and e.aggregate_type=$2 and e.aggregate_id=$3
		order by e.occurred_at desc limit 100`, actor.TenantID, objectType, objectID)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Timeline query failed", err.Error())
		return
	}
	defer rows.Close()
	items := scanEventRows(rows)
	writeJSON(w, http.StatusOK, items, map[string]any{"objectType": objectType, "objectId": objectID})
}

func (a *App) handleObjectSummary(w http.ResponseWriter, r *http.Request, actor Actor) {
	objectType := r.PathValue("type")
	objectID := r.PathValue("id")
	title := a.lookupTitle(r.Context(), actor.TenantID, objectType, objectID)
	if title == objectID {
		writeProblem(w, http.StatusNotFound, "Object not found", "The object is not visible to this persona.")
		return
	}
	var relationships, events, tasks int
	_ = a.q(r.Context()).QueryRowContext(r.Context(), `select count(*) from relationships where tenant_id=$1 and (source_id=$2 or target_id=$2)`, actor.TenantID, objectID).Scan(&relationships)
	_ = a.q(r.Context()).QueryRowContext(r.Context(), `select count(*) from events where tenant_id=$1 and aggregate_type=$2 and aggregate_id=$3`, actor.TenantID, objectType, objectID).Scan(&events)
	_ = a.q(r.Context()).QueryRowContext(r.Context(), `select count(*) from tasks where tenant_id=$1 and object_type=$2 and object_id=$3 and status='Open'`, actor.TenantID, objectType, objectID).Scan(&tasks)
	writeJSON(w, http.StatusOK, map[string]any{"objectType": objectType, "id": objectID, "title": title, "relationshipCount": relationships, "eventCount": events, "openTaskCount": tasks}, nil)
}

func (a *App) handleEvidenceUploadURL(w http.ResponseWriter, r *http.Request, actor Actor) {
	evidence, err := a.lookupEvidenceAccess(r, actor)
	if err != nil {
		writeProblem(w, http.StatusNotFound, "Evidence not found", "The evidence item is not visible to this persona.")
		return
	}
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Upload URL failed", err.Error())
		return
	}
	defer tx.Rollback()
	if err := a.authorize(r.Context(), tx, actor, "create_evidence", "Evidence", evidence.id, evidence.region, evidence.ownerID, evidence.sensitivity); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot upload evidence.")
		return
	}
	storageKey := fallback(evidence.storageKey, actor.TenantID+"/"+evidence.id+"/"+evidence.fileName)
	_, _ = tx.ExecContext(r.Context(), `update evidence set storage_key=$3, uploaded_by=$4, uploaded_at=now(), status='Upload URL issued', updated_at=now(), version=version+1 where tenant_id=$1 and id=$2`, actor.TenantID, evidence.id, storageKey, actor.ID)
	_ = a.insertEvent(r.Context(), tx, actor, "EvidenceUploadUrlIssued", "Evidence", evidence.id, map[string]any{"storageKey": storageKey})
	_ = a.insertEvent(r.Context(), tx, actor, "EvidenceVersionCreated", "Evidence", evidence.id, map[string]any{"version": evidence.version + 1})
	if err := tx.Commit(); err != nil {
		writeProblem(w, http.StatusInternalServerError, "Upload URL commit failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"method": "PUT", "uploadUrl": publicMinIOURL(evidence.bucket, storageKey), "expiresAt": time.Now().Add(15 * time.Minute).UTC().Format(time.RFC3339)}, nil)
}

func (a *App) handleEvidenceDownloadURL(w http.ResponseWriter, r *http.Request, actor Actor) {
	evidence, err := a.lookupEvidenceAccess(r, actor)
	if err != nil {
		writeProblem(w, http.StatusNotFound, "Evidence not found", "The evidence item is not visible to this persona.")
		return
	}
	tx, err := a.q(r.Context()).BeginTx(r.Context(), nil)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Download URL failed", err.Error())
		return
	}
	defer tx.Rollback()
	if err := a.authorize(r.Context(), tx, actor, "read", "Evidence", evidence.id, evidence.region, evidence.ownerID, evidence.sensitivity); err != nil {
		writeProblem(w, http.StatusForbidden, "Access denied", "This persona cannot download this evidence.")
		return
	}
	storageKey := fallback(evidence.storageKey, actor.TenantID+"/"+evidence.id+"/"+evidence.fileName)
	_ = a.insertEvent(r.Context(), tx, actor, "EvidenceDownloaded", "Evidence", evidence.id, map[string]any{"storageKey": storageKey})
	if err := tx.Commit(); err != nil {
		writeProblem(w, http.StatusInternalServerError, "Download URL commit failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"method": "GET", "downloadUrl": publicMinIOURL(evidence.bucket, storageKey), "expiresAt": time.Now().Add(15 * time.Minute).UTC().Format(time.RFC3339)}, nil)
}

type evidenceAccess struct {
	id, fileName, sensitivity, ownerID, region, bucket, storageKey string
	version                                                        int
}

func (a *App) lookupEvidenceAccess(r *http.Request, actor Actor) (evidenceAccess, error) {
	id := r.PathValue("id")
	var item evidenceAccess
	err := a.q(r.Context()).QueryRowContext(r.Context(), `select id, file_name, sensitivity, owner_id, region, storage_bucket, coalesce(storage_key,''), version
		from evidence where tenant_id=$1 and id=$2 and ($3='Global' or region=$3)`, actor.TenantID, id, actor.Region).
		Scan(&item.id, &item.fileName, &item.sensitivity, &item.ownerID, &item.region, &item.bucket, &item.storageKey, &item.version)
	if err != nil {
		return evidenceAccess{}, err
	}
	return item, nil
}

func publicMinIOURL(bucket, key string) string {
	cleanKey := strings.TrimLeft(key, "/")
	return "http://localhost:9000/" + bucket + "/" + cleanKey
}

func scanEventRows(rows *sql.Rows) []map[string]any {
	items := []map[string]any{}
	for rows.Next() {
		var id, eventType, aggregateType, aggregateID, actorName, occurred string
		var raw []byte
		_ = rows.Scan(&id, &eventType, &aggregateType, &aggregateID, &actorName, &raw, &occurred)
		items = append(items, map[string]any{"id": id, "eventType": eventType, "aggregateType": aggregateType, "aggregateId": aggregateID, "actor": actorName, "payload": rawJSON(raw), "occurredAt": occurred})
	}
	return items
}

func rawJSON(raw []byte) map[string]any {
	var payload map[string]any
	_ = json.Unmarshal(raw, &payload)
	return payload
}
