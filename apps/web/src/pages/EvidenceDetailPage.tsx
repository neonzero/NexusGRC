import { useParams } from "react-router-dom";
import type { ReactNode } from "react";
import { UploadCloud, UserRound, Landmark, Lock, ShieldCheck, Activity, Database, FileText, Calendar, Fingerprint } from "lucide-react";
import { ObjectDetailShell } from "../components/ObjectDetailShell";
import {
  useEvidence,
  useObjectSummary,
  useObjectTimeline,
  useRelationships,
  useControls,
  useAuditTests
} from "../hooks/useApi";
import { useIssueEvidenceUploadURL, useIssueEvidenceDownloadURL, useReuseEvidence } from "../hooks/useApi";
import type { Control, AuditTest, Relationship } from "../api";

type MetaProps = { icon: ReactNode; label: string; value: string };
function Meta({ icon, label, value }: MetaProps) {
  return (
    <div className="meta">
      {icon}
      <span>{label}</span>
      <strong>{value}</strong>
    </div>
  );
}

export function EvidenceDetailPage({ personaId }: { personaId: string }) {
  const { id } = useParams<{ id: string }>();
  const evidenceId = id ?? "ev-duplicate-report";

  const { data: evidence } = useEvidence(personaId);
  const { data: relationships } = useRelationships(personaId);
  const { data: controls } = useControls(personaId);
  const { data: auditTests } = useAuditTests(personaId);
  const { data: summary } = useObjectSummary(personaId, "Evidence", evidenceId);
  const { data: timeline } = useObjectTimeline(personaId, "Evidence", evidenceId);

  const uploadURL = useIssueEvidenceUploadURL(personaId);
  const downloadURL = useIssueEvidenceDownloadURL(personaId);
  const reuseEvidence = useReuseEvidence(personaId);

  const selectedEvidence = evidence?.find(e => e.id === evidenceId);

  if (!selectedEvidence) {
    return <div className="empty-state">Loading evidence...</div>;
  }

  const linkedControls = controlsForEvidence(controls ?? [], relationships ?? [], evidenceId);
  const linkedAuditTests = auditTestsForEvidence(auditTests ?? [], relationships ?? [], evidenceId);

  return (
    <div className="content-page">
      <ObjectDetailShell
        title={selectedEvidence.title}
        subtitle="Evidence record"
        status={selectedEvidence.status}
        children={{
          overview: (
            <div className="control-detail" data-testid="evidence-detail">
              <div className="detail-heading">
                <div>
                  <p className="eyebrow">Evidence record</p>
                  <h2>{selectedEvidence.title}</h2>
                </div>
                <span className="status">{selectedEvidence.status}</span>
              </div>
              <p>{selectedEvidence.description}</p>
              <div className="metadata-grid">
                <Meta icon={<FileText size={16} />} label="File name" value={selectedEvidence.fileName} />
                <Meta icon={<Lock size={16} />} label="Sensitivity" value={selectedEvidence.sensitivity} />
                <Meta icon={<UserRound size={16} />} label="Business unit" value={selectedEvidence.businessUnit} />
                <Meta icon={<ShieldCheck size={16} />} label="Region" value={selectedEvidence.region} />
              </div>
              <div className="metadata-grid">
                <Meta icon={<Fingerprint size={16} />} label="Checksum" value={selectedEvidence.checksum} />
                <Meta icon={<Calendar size={16} />} label="Version" value={selectedEvidence.version} />
              </div>
              {summary && (
                <div className="metadata-grid">
                  <Meta icon={<Activity size={16} />} label="Timeline events" value={String(summary.eventCount)} />
                  <Meta icon={<Database size={16} />} label="Object ID" value={summary.id} />
                </div>
              )}
            </div>
          ),
          relationships: (
            <div className="impact-grid two" data-testid="evidence-relationships-panel">
              <div className="impact-column">
                <h3>Linked Controls ({linkedControls.length})</h3>
                {linkedControls.map(control => (
                  <div key={control.id} className="impact-item">
                    <strong>{control.title}</strong>
                    <span>{control.effectiveness}</span>
                    <span>{control.frequency}</span>
                  </div>
                ))}
                {linkedControls.length === 0 && <EmptyState text="No controls linked to this evidence." />}
              </div>
              <div className="impact-column">
                <h3>Linked Audit Tests ({linkedAuditTests.length})</h3>
                {linkedAuditTests.map(test => (
                  <div key={test.id} className="impact-item">
                    <strong>{test.title}</strong>
                    <span>{test.result}</span>
                    <span>{test.status}</span>
                  </div>
                ))}
                {linkedAuditTests.length === 0 && <EmptyState text="No audit tests linked to this evidence." />}
              </div>
            </div>
          ),
          evidence: (
            <div className="record-list" data-testid="evidence-file-panel">
              <div className="data-card">
                <UploadCloud size={20} />
                <div>
                  <strong>Evidence File Management</strong>
                  <p>Issue upload/download URLs and manage evidence access.</p>
                </div>
              </div>
              <div className="record-actions">
                <button
                  className="primary-button"
                  type="button"
                  onClick={() => uploadURL.mutate(evidenceId)}
                >
                  <UploadCloud size={16} />
                  Issue Upload URL
                </button>
                <button
                  className="secondary-button"
                  type="button"
                  onClick={() => downloadURL.mutate(evidenceId)}
                >
                  <UploadCloud size={16} />
                  Issue Download URL
                </button>
                <button
                  className="primary-button"
                  type="button"
                  onClick={() => reuseEvidence.mutate(evidenceId)}
                >
                  <ShieldCheck size={16} />
                  Reuse For Audit
                </button>
              </div>
            </div>
          ),
          timeline: <Timeline events={timeline ?? []} empty="No events yet for this evidence." />,
          workflow: (
            <div className="record-list" data-testid="evidence-workflow-panel">
              <div className="data-card">
                <ShieldCheck size={20} />
                <div>
                  <strong>Evidence Lifecycle</strong>
                  <p>Evidence can be reused across controls and audit tests, maintaining traceability and access logging.</p>
                </div>
              </div>
              {linkedControls.length > 0 && (
                <div className="record-card">
                  <strong>Evidence Reuse Summary</strong>
                  <p>This evidence is linked to {linkedControls.length} control(s) and {linkedAuditTests.length} audit test(s).</p>
                  <small>Access to this evidence is logged for audit purposes.</small>
                </div>
              )}
            </div>
          ),
          issues: (
            <div className="record-list" data-testid="evidence-usage-panel">
              <div className="data-card">
                <FileText size={20} />
                <div>
                  <strong>Evidence Usage</strong>
                  <p>Track where this evidence is being used across controls and audit tests.</p>
                </div>
              </div>
              {linkedControls.map(control => (
                <div className="record-card" key={`control-${control.id}`}>
                  <strong>Control: {control.title}</strong>
                  <p>{control.description}</p>
                  <small>{control.effectiveness} · {control.automation}</small>
                </div>
              ))}
              {linkedAuditTests.map(test => (
                <div className="record-card" key={`test-${test.id}`}>
                  <strong>Audit Test: {test.title}</strong>
                  <p>{test.procedure}</p>
                  <small>{test.result} · {test.status}</small>
                </div>
              ))}
              {linkedControls.length === 0 && linkedAuditTests.length === 0 && <EmptyState text="This evidence is not currently linked to any controls or audit tests." />}
            </div>
          ),
          audit: <Timeline events={timeline ?? []} empty="No audit trail events yet." />
        }}
      />
    </div>
  );
}

function controlsForEvidence(controls: Control[], relationships: Relationship[], evidenceId: string) {
  const ids = new Set(
    relationships
      .filter(rel =>
        rel.status === "Active" &&
        rel.sourceType === "Evidence" &&
        rel.sourceId === evidenceId &&
        rel.targetType === "Control"
      )
      .map(rel => rel.targetId)
  );
  return controls.filter(item => ids.has(item.id));
}

function auditTestsForEvidence(auditTests: AuditTest[], relationships: Relationship[], evidenceId: string) {
  const ids = new Set(
    relationships
      .filter(rel =>
        rel.status === "Active" &&
        rel.sourceType === "Evidence" &&
        rel.sourceId === evidenceId &&
        rel.targetType === "AuditTest"
      )
      .map(rel => rel.targetId)
  );
  return auditTests.filter(item => ids.has(item.id));
}

function Timeline({ events, empty }: { events: Array<{ id: string; eventType: string; aggregateType: string; actor: string; occurredAt: string }>; empty: string }) {
  return (
    <div className="event-list">
      {events.length === 0 ? <EmptyState text={empty} /> : null}
      {events.map((event) => (
        <div key={event.id} className="event-row">
          <span>{event.eventType}</span>
          <strong>{event.aggregateType}</strong>
          <small>{event.actor} · {new Date(event.occurredAt).toLocaleString()}</small>
        </div>
      ))}
    </div>
  );
}

function EmptyState({ text }: { text: string }) {
  return <div className="empty-state">{text}</div>;
}