import { useParams } from "react-router-dom";
import type { ReactNode } from "react";
import { FileSearch, UserRound, ShieldCheck, AlertTriangle, Activity, Database, Clock, CheckCircle2, XCircle } from "lucide-react";
import { ObjectDetailShell } from "../components/ObjectDetailShell";
import {
  useAuditTests,
  useControls,
  useFindings,
  useObjectSummary,
  useObjectTimeline,
  useEvidence,
  useRelationships,
  useTasks
} from "../hooks/useApi";
import type { Control, Evidence, Relationship, Task } from "../api";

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

export function AuditTestDetailPage({ personaId }: { personaId: string }) {
  const { id } = useParams<{ id: string }>();
  const testId = id ?? "test-duplicate";

  const { data: auditTests } = useAuditTests(personaId);
  const { data: controls } = useControls(personaId);
  const { data: findings } = useFindings(personaId);
  const { data: evidence } = useEvidence(personaId);
  const { data: relationships } = useRelationships(personaId);
  const { data: tasks } = useTasks(personaId);
  const { data: summary } = useObjectSummary(personaId, "AuditTest", testId);
  const { data: timeline } = useObjectTimeline(personaId, "AuditTest", testId);

  const selectedTest = auditTests?.find(t => t.id === testId);

  if (!selectedTest) {
    return <div className="empty-state">Loading audit test...</div>;
  }

  const linkedControl = controls?.find(c => c.id === selectedTest.controlId);
  const relatedFindings = findings?.filter(f => f.auditTest === testId);
  const linkedEvidence = evidenceForAuditTest(evidence ?? [], relationships ?? [], testId);
  const relatedTasks = tasks?.filter(t => t.objectId === testId || t.objectType === "AuditTest");

  return (
    <div className="content-page">
      <ObjectDetailShell
        title={selectedTest.title}
        subtitle="Audit test procedure"
        status={selectedTest.status}
        children={{
          overview: (
            <div className="control-detail" data-testid="audit-test-detail">
              <div className="detail-heading">
                <div>
                  <p className="eyebrow">Audit test procedure</p>
                  <h2>{selectedTest.title}</h2>
                </div>
                <span className={`status ${selectedTest.result === "Failed" ? "danger" : selectedTest.result === "Passed" ? "ok" : "warning"}`}>
                  {selectedTest.result}
                </span>
              </div>
              <div className="data-card">
                <FileSearch size={20} />
                <div>
                  <strong>Test Procedure</strong>
                  <p>{selectedTest.procedure}</p>
                </div>
              </div>
              <div className="metadata-grid">
                <Meta icon={<ShieldCheck size={16} />} label="Control" value={selectedTest.control} />
                <Meta icon={<AlertTriangle size={16} />} label="Status" value={selectedTest.status} />
                <Meta icon={<FileSearch size={16} />} label="Region" value={selectedTest.region} />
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
            <div className="impact-grid two" data-testid="audit-test-relationships-panel">
              {linkedControl && (
                <div className="impact-column">
                  <h3>Related Control</h3>
                  <div className="impact-item">
                    <strong>{linkedControl.title}</strong>
                    <span>{linkedControl.effectiveness}</span>
                    <span>{linkedControl.type}</span>
                  </div>
                </div>
              )}
              <div className="impact-column">
                <h3>Test Results</h3>
                <div className="impact-item">
                  <strong>Result</strong>
                  <span className={`status ${selectedTest.result === "Failed" ? "danger" : "ok"}`}>
                    {selectedTest.result}
                  </span>
                  <span>{selectedTest.status}</span>
                </div>
                <div className="impact-item">
                  <strong>Conclusion</strong>
                  <span>{selectedTest.conclusion}</span>
                </div>
              </div>
            </div>
          ),
          evidence: (
            <div className="record-list" data-testid="audit-test-evidence-panel">
              <div className="data-card">
                <FileSearch size={20} />
                <div>
                  <strong>Requested Evidence</strong>
                  <p>{selectedTest.requestedEvidence}</p>
                </div>
              </div>
              {linkedEvidence.map(evidence => (
                <div className="record-card" key={evidence.id}>
                  <strong>{evidence.title}</strong>
                  <p>{evidence.description}</p>
                  <small>{evidence.fileName} · {evidence.sensitivity}</small>
                  <span className="status">{evidence.status}</span>
                </div>
              ))}
              {linkedEvidence.length === 0 && <EmptyState text="No evidence linked to this audit test." />}
            </div>
          ),
          timeline: <Timeline events={timeline ?? []} empty="No events yet for this audit test." />,
          workflow: (
            <div className="record-list" data-testid="audit-test-workflow-panel">
              <div className="data-card">
                <Clock size={20} />
                <div>
                  <strong>Test Execution</strong>
                  <p>{relatedTasks?.length ?? 0} tasks related to this audit test.</p>
                </div>
              </div>
              {relatedTasks?.map(task => (
                <div className="task-item" key={task.id}>
                  <div>
                    <strong>{task.title}</strong>
                    <p>{task.description}</p>
                    <small>{task.assignee} · {task.priority} · due {task.dueAt}</small>
                  </div>
                  <span className="status">{task.status}</span>
                </div>
              ))}
            </div>
          ),
          issues: (
            <div className="record-list" data-testid="audit-test-findings-panel">
              <div className="data-card">
                {selectedTest.result === "Failed" ? (
                  <>
                    <XCircle size={20} />
                    <div>
                      <strong>Failed Test</strong>
                      <p>This audit test failed and created {relatedFindings?.length ?? 0} findings requiring remediation.</p>
                    </div>
                  </>
                ) : (
                  <>
                    <CheckCircle2 size={20} />
                    <div>
                      <strong>Test Passed</strong>
                      <p>This audit test passed successfully.</p>
                    </div>
                  </>
                )}
              </div>
              {relatedFindings?.map(finding => (
                <div key={finding.id} className="record-card">
                  <div className="record-main">
                    <div>
                      <strong>{finding.title}</strong>
                      <p>{finding.description}</p>
                      <small>{finding.severity} · {finding.status}</small>
                    </div>
                    <span className="status danger">{finding.severity}</span>
                  </div>
                </div>
              ))}
            </div>
          ),
          audit: <Timeline events={timeline ?? []} empty="No audit trail events yet." />
        }}
      />
    </div>
  );
}

function evidenceForAuditTest(evidence: Evidence[], relationships: Relationship[], testId: string) {
  const ids = new Set(
    relationships
      .filter(rel =>
        rel.status === "Active" &&
        rel.sourceType === "Evidence" &&
        rel.targetType === "AuditTest" &&
        rel.targetId === testId
      )
      .map(rel => rel.sourceId)
  );
  return evidence.filter(item => ids.has(item.id));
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