import { useParams } from "react-router-dom";
import type { ReactNode } from "react";
import { AlertTriangle, UserRound, Landmark, FileSearch, GitBranch, Siren, ListChecks, Activity, Database, ShieldCheck, Clock } from "lucide-react";
import { ObjectDetailShell } from "../components/ObjectDetailShell";
import {
  useActionPlans,
  useAuditTests,
  useControls,
  useFindings,
  useIssues,
  useObjectSummary,
  useObjectTimeline,
  useObligations,
  useRelationships,
  useRisks,
  useTasks
} from "../hooks/useApi";
import type { ActionPlan, AuditTest, Control, Issue, Obligation, Relationship, Risk, Task } from "../api";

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

export function FindingDetailPage({ personaId }: { personaId: string }) {
  const { id } = useParams<{ id: string }>();
  const findingId = id ?? "fnd-duplicate-test";

  const { data: finding } = useFindings(personaId);
  const { data: relationships } = useRelationships(personaId);
  const { data: controls } = useControls(personaId);
  const { data: risks } = useRisks(personaId);
  const { data: obligations } = useObligations(personaId);
  const { data: auditTests } = useAuditTests(personaId);
  const { data: issues } = useIssues(personaId);
  const { data: actionPlans } = useActionPlans(personaId);
  const { data: tasks } = useTasks(personaId);
  const { data: summary } = useObjectSummary(personaId, "Finding", findingId);
  const { data: timeline } = useObjectTimeline(personaId, "Finding", findingId);

  const selectedFinding = finding?.find(f => f.id === findingId);

  if (!selectedFinding) {
    return <div className="empty-state">Loading finding...</div>;
  }

  const linkedControl = controls?.find(c => c.id === selectedFinding.control);
  const linkedRisk = risks?.find(r => r.id === selectedFinding.risk);
  const linkedObligation = obligations?.find(o => o.id === selectedFinding.obligation);
  const linkedAuditTest = auditTests?.find(t => t.id === selectedFinding.auditTest);
  const relatedIssues = issues?.filter(i => i.sourceId === findingId && i.sourceType === "Finding");
  const issueIds = new Set(relatedIssues?.map(i => i.id) ?? []);
  const relatedActions = actionPlans?.filter(a => issueIds.has(a.issueId));
  const relatedTasks = tasks?.filter(t => t.objectId === findingId || t.description.toLowerCase().includes("finding"));

  return (
    <div className="content-page">
      <ObjectDetailShell
        title={selectedFinding.title}
        subtitle="Audit finding"
        status={`${selectedFinding.severity} · ${selectedFinding.status}`}
        children={{
          overview: (
            <div className="control-detail" data-testid="finding-detail">
              <div className="detail-heading">
                <div>
                  <p className="eyebrow">Audit finding</p>
                  <h2>{selectedFinding.title}</h2>
                </div>
                <span className="status danger">{selectedFinding.severity}</span>
              </div>
              <p>{selectedFinding.description}</p>
              <div className="metadata-grid">
                <Meta icon={<UserRound size={16} />} label="Owner" value={selectedFinding.owner} />
                <Meta icon={<Landmark size={16} />} label="Business unit" value={selectedFinding.businessUnit} />
                <Meta icon={<AlertTriangle size={16} />} label="Status" value={selectedFinding.status} />
                <Meta icon={<FileSearch size={16} />} label="Region" value={selectedFinding.region} />
              </div>
              {summary && (
                <div className="metadata-grid">
                  <Meta icon={<GitBranch size={16} />} label="Relationships" value={String(summary.relationshipCount)} />
                  <Meta icon={<Activity size={16} />} label="Timeline events" value={String(summary.eventCount)} />
                  <Meta icon={<Siren size={16} />} label="Open issues" value={String(relatedIssues?.length ?? 0)} />
                  <Meta icon={<Database size={16} />} label="Finding ID" value={summary.id} />
                </div>
              )}
            </div>
          ),
          relationships: (
            <div className="impact-grid two" data-testid="finding-relationships-panel">
              {linkedControl && <ImpactColumn title="Related Control" items={[[linkedControl.title, linkedControl.effectiveness, linkedControl.frequency]]} />}
              {linkedRisk && <ImpactColumn title="Related Risk" items={[[linkedRisk.title, linkedRisk.exposure, String(linkedRisk.residualScore)]]} />}
              {linkedObligation && <ImpactColumn title="Related Obligation" items={[[linkedObligation.title, linkedObligation.coverage, linkedObligation.domain]]} />}
              {linkedAuditTest && <ImpactColumn title="Audit Test" items={[[linkedAuditTest.title, linkedAuditTest.result, linkedAuditTest.status]]} />}
            </div>
          ),
          evidence: (
            <div className="record-list" data-testid="finding-evidence-panel">
              <div className="data-card">
                <FileSearch size={20} />
                <div>
                  <strong>Finding Evidence</strong>
                  <p>Audit testing evidence and documentation supporting this finding.</p>
                </div>
              </div>
              {linkedAuditTest && (
                <div className="record-card">
                  <strong>{linkedAuditTest.title}</strong>
                  <p>{linkedAuditTest.procedure}</p>
                  <small>Requested evidence: {linkedAuditTest.requestedEvidence}</small>
                  <span className="status">{linkedAuditTest.result}</span>
                </div>
              )}
            </div>
          ),
          timeline: <Timeline events={timeline ?? []} empty="No events yet for this finding." />,
          workflow: (
            <div className="record-list" data-testid="finding-workflow-panel">
              <div className="data-card">
                <Siren size={20} />
                <div>
                  <strong>Remediation Required</strong>
                  <p>This finding has created {relatedIssues?.length ?? 0} issues requiring remediation actions.</p>
                </div>
              </div>
              {relatedIssues?.map(issue => (
                <div className="issue-row" key={issue.id}>
                  <div>
                    <strong>{issue.title}</strong>
                    <p>{issue.description}</p>
                    <small>{issue.owner} · due {issue.dueAt}</small>
                  </div>
                  <span className="status danger">{issue.severity}</span>
                </div>
              ))}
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
            <div className="record-list" data-testid="finding-issues-panel">
              {relatedIssues?.length === 0 ? <EmptyState text="No issues created from this finding." /> : null}
              {relatedIssues?.map(issue => (
                <div key={issue.id} className="issue-row">
                  <div>
                    <strong>{issue.title}</strong>
                    <p>{issue.description}</p>
                    <small>{issue.owner} · {issue.status} · due {issue.dueAt}</small>
                    {relatedActions?.filter(a => a.issueId === issue.id).map(action => (
                      <small key={action.id}>Action: {action.title} · {action.status}</small>
                    ))}
                  </div>
                  <span className="status danger">{issue.severity}</span>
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