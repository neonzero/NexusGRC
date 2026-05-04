import { useParams } from "react-router-dom";
import type { ReactNode } from "react";
import {
  useActionPlans,
  useAuditTests,
  useCompleteTask,
  useControl,
  useControlImpact,
  useEvidence,
  useIssueEvidenceDownloadURL,
  useIssueEvidenceUploadURL,
  useObjectSummary,
  useObjectTimeline,
  useRCSA,
  useRelationships,
  useReuseEvidence,
  useTasks
} from "../hooks/useApi";
import { ObjectDetailShell } from "../components/ObjectDetailShell";
import { UserRound, Landmark, Gauge, Fingerprint, GitBranch, Activity, Workflow, Database, UploadCloud, Download, Link2, ClipboardCheck } from "lucide-react";
import type { ActionPlan, AuditTest, Evidence, Relationship, RCSA, Task } from "../api";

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

export function ControlDetailPage({ personaId }: { personaId: string }) {
  const { id } = useParams<{ id: string }>();
  const controlId = id ?? "ctrl-duplicate-invoice";

  const { data: control } = useControl(personaId, controlId);
  const { data: impact } = useControlImpact(personaId, controlId);
  const { data: summary } = useObjectSummary(personaId, "Control", controlId);
  const { data: timeline } = useObjectTimeline(personaId, "Control", controlId);
  const { data: relationships } = useRelationships(personaId);
  const { data: evidence } = useEvidence(personaId);
  const { data: tasks } = useTasks(personaId);
  const { data: rcsa } = useRCSA(personaId);
  const { data: auditTests } = useAuditTests(personaId);
  const { data: actionPlans } = useActionPlans(personaId);
  const uploadURL = useIssueEvidenceUploadURL(personaId);
  const downloadURL = useIssueEvidenceDownloadURL(personaId);
  const reuseEvidence = useReuseEvidence(personaId);
  const completeTask = useCompleteTask(personaId);

  if (!control) {
    return <div className="empty-state">Loading control...</div>;
  }

  const linkedEvidence = linkedEvidenceForControl(evidence ?? [], relationships ?? [], controlId);
  const relatedRCSA = (rcsa ?? []).filter((item) => item.control === control.title);
  const relatedAuditTests = (auditTests ?? []).filter((item) => item.control === control.title);
  const relatedTasks = linkedTasksForControl(tasks ?? [], relatedRCSA, relatedAuditTests, controlId);
  const issueIds = new Set((impact?.issues ?? []).map((item) => item.id));
  const relatedActions = (actionPlans ?? []).filter((item) => issueIds.has(item.issueId));

  return (
    <div className="content-page">
      <ObjectDetailShell
        title={control.title}
        subtitle="Platform control object"
        status={control.effectiveness}
        children={{
          overview: (
            <div className="control-detail" data-testid="control-detail">
              <div className="detail-heading">
                <div>
                  <p className="eyebrow">Platform control object</p>
                  <h2>{control.title}</h2>
                </div>
                <span className="status">{control.effectiveness}</span>
              </div>
              <p>{control.description}</p>
              <div className="metadata-grid">
                <Meta icon={<UserRound size={16} />} label="Owner" value={control.ownerName} />
                <Meta icon={<Landmark size={16} />} label="Business unit" value={control.businessUnit} />
                <Meta icon={<Gauge size={16} />} label="Frequency" value={control.frequency} />
                <Meta icon={<Fingerprint size={16} />} label="Automation" value={control.automation} />
              </div>
              {summary && (
                <div className="metadata-grid">
                  <Meta icon={<GitBranch size={16} />} label="Relationships" value={String(summary.relationshipCount)} />
                  <Meta icon={<Activity size={16} />} label="Timeline events" value={String(summary.eventCount)} />
                  <Meta icon={<Workflow size={16} />} label="Open tasks" value={String(summary.openTaskCount)} />
                  <Meta icon={<Database size={16} />} label="Object ID" value={summary.id} />
                </div>
              )}
            </div>
          ),
          relationships: (
            <div className="impact-grid" data-testid="impact-panel">
              <ImpactColumn title="Risks" items={(impact?.risks ?? []).map((item) => [item.title, item.exposure, item.residualScore.toString()])} />
              <ImpactColumn title="Obligations" items={(impact?.obligations ?? []).map((item) => [item.title, item.coverage, item.domain])} />
              <ImpactColumn title="Findings" items={(impact?.findings ?? []).map((item) => [item.title, item.severity, item.status])} />
              <ImpactColumn title="Issues" items={(impact?.issues ?? []).map((item) => [item.title, item.severity, item.status])} />
            </div>
          ),
          evidence: (
            <div className="record-list" data-testid="control-evidence-panel">
              {linkedEvidence.length === 0 ? <EmptyState text="No evidence linked to this control." /> : null}
              {linkedEvidence.map((item) => (
                <div key={item.id} className="record-card">
                  <div className="record-main">
                    <div>
                      <strong>{item.title}</strong>
                      <p>{item.description}</p>
                      <small>{item.fileName} · {item.sensitivity} · {item.status}</small>
                    </div>
                    <span className="status">{item.version}</span>
                  </div>
                  <div className="record-actions">
                    <button className="secondary-button" type="button" onClick={() => uploadURL.mutate(item.id)}>
                      <UploadCloud size={16} />
                      Issue Upload URL
                    </button>
                    <button className="secondary-button" type="button" onClick={() => downloadURL.mutate(item.id)}>
                      <Download size={16} />
                      Issue Download URL
                    </button>
                    <button className="primary-button" type="button" onClick={() => reuseEvidence.mutate(item.id)}>
                      <Link2 size={16} />
                      Reuse For Audit
                    </button>
                  </div>
                </div>
              ))}
            </div>
          ),
          timeline: (
            <div className="event-list" data-testid="object-timeline">
              {(timeline ?? []).length === 0 ? <EmptyState text="No events yet for the selected control." /> : null}
              {(timeline ?? []).map((event) => (
                <div key={event.id} className="event-row">
                  <span>{event.eventType}</span>
                  <strong>{event.aggregateType}</strong>
                  <small>{event.actor} · {new Date(event.occurredAt).toLocaleString()}</small>
                </div>
              ))}
            </div>
          ),
          workflow: (
            <div className="record-list" data-testid="control-workflow-panel">
              <WorkflowBanner controlEffectiveness={control.effectiveness} rcsa={relatedRCSA} auditTests={relatedAuditTests} />
              {relatedTasks.length === 0 ? <EmptyState text="No active workflow tasks for this control." /> : null}
              {relatedTasks.map((task) => (
                <div key={task.id} className="task-item">
                  <div>
                    <strong>{task.title}</strong>
                    <p>{task.description}</p>
                    <small>{task.assignee} · {task.priority} · due {task.dueAt}</small>
                  </div>
                  <button className="secondary-button" type="button" disabled={task.status === "Completed"} onClick={() => completeTask.mutate(task.id)}>
                    <ClipboardCheck size={16} />
                    {task.status === "Completed" ? "Completed" : "Complete"}
                  </button>
                </div>
              ))}
            </div>
          ),
          issues: (
            <div className="record-list" data-testid="control-issues-panel">
              {(impact?.issues ?? []).length === 0 ? <EmptyState text="No issues linked to this control." /> : null}
              {(impact?.issues ?? []).map((issue) => (
                <div key={issue.id} className="issue-row">
                  <div>
                    <strong>{issue.title}</strong>
                    <p>{issue.description}</p>
                    <small>{issue.owner} · due {issue.dueAt}</small>
                    {relatedActions.filter((action) => action.issueId === issue.id).map((action) => (
                      <small key={action.id}>Action: {action.title} · {action.status}</small>
                    ))}
                  </div>
                  <span className="status danger">{issue.severity}</span>
                </div>
              ))}
            </div>
          ),
          audit: (
            <div className="event-list" data-testid="control-audit-panel">
              {(timeline ?? []).length === 0 ? <EmptyState text="No audit trail events yet." /> : null}
              {(timeline ?? []).map((event) => (
                <div key={event.id} className="event-row">
                  <span>{event.eventType}</span>
                  <strong>{event.aggregateType}</strong>
                  <small>{event.actor} · {new Date(event.occurredAt).toLocaleString()}</small>
                </div>
              ))}
            </div>
          )
        }}
      />
    </div>
  );
}

function ImpactColumn({ title, items }: { title: string; items: string[][] }) {
  return (
    <div className="impact-column">
      <h3>{title}</h3>
      {items.map((item, idx) => (
        <div key={idx} className="impact-item">
          <strong>{item[0]}</strong>
          <span>{item[1]}</span>
          <span>{item[2]}</span>
        </div>
      ))}
      {items.length === 0 && <EmptyState text={`No ${title.toLowerCase()} linked.`} />}
    </div>
  );
}

function EmptyState({ text }: { text: string }) {
  return <div className="empty-state">{text}</div>;
}

function linkedEvidenceForControl(evidence: Evidence[], relationships: Relationship[], controlId: string) {
  const ids = new Set(
    relationships
      .filter((rel) =>
        rel.status === "Active" &&
        ((rel.sourceType === "Evidence" && rel.targetType === "Control" && rel.targetId === controlId) ||
          (rel.targetType === "Evidence" && rel.sourceType === "Control" && rel.sourceId === controlId))
      )
      .map((rel) => (rel.sourceType === "Evidence" ? rel.sourceId : rel.targetId))
  );
  return evidence.filter((item) => ids.has(item.id));
}

function linkedTasksForControl(tasks: Task[], rcsa: RCSA[], auditTests: AuditTest[], controlId: string) {
  const objectIds = new Set<string>([controlId, ...rcsa.map((item) => item.id), ...auditTests.map((item) => item.id)]);
  return tasks.filter((task) => objectIds.has(task.objectId) || task.description.toLowerCase().includes("duplicate invoice"));
}

function WorkflowBanner({ controlEffectiveness, rcsa, auditTests }: { controlEffectiveness: string; rcsa: RCSA[]; auditTests: AuditTest[] }) {
  const openRCSA = rcsa.find((item) => item.status !== "Submitted");
  const openAudit = auditTests.find((item) => item.status !== "Completed");
  return (
    <div className="data-card">
      <Workflow size={20} />
      <div>
        <strong>{controlEffectiveness}</strong>
        <p>
          {openRCSA ? `RCSA ${openRCSA.status.toLowerCase()} and due ${openRCSA.dueAt}. ` : "RCSA submitted. "}
          {openAudit ? `Audit test ${openAudit.status.toLowerCase()} with result ${openAudit.result}.` : "Audit testing completed."}
        </p>
      </div>
    </div>
  );
}
