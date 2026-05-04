import type { ReactNode } from "react";
import { useParams } from "react-router-dom";
import { Activity, AlertTriangle, Database, Gauge, GitBranch, Landmark, ShieldCheck, UserRound, Workflow } from "lucide-react";
import { ObjectDetailShell } from "../components/ObjectDetailShell";
import {
  useActionPlans,
  useControls,
  useFindings,
  useIssues,
  useObjectSummary,
  useObjectTimeline,
  useObligations,
  useRelationships,
  useRisk,
  useTasks
} from "../hooks/useApi";
import type { Control, Obligation, Relationship } from "../api";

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

export function RiskDetailPage({ personaId }: { personaId: string }) {
  const { id } = useParams<{ id: string }>();
  const riskId = id ?? "risk-duplicate";
  const { data: risk } = useRisk(personaId, riskId);
  const { data: relationships } = useRelationships(personaId);
  const { data: controls } = useControls(personaId);
  const { data: obligations } = useObligations(personaId);
  const { data: findings } = useFindings(personaId);
  const { data: issues } = useIssues(personaId);
  const { data: actionPlans } = useActionPlans(personaId);
  const { data: tasks } = useTasks(personaId);
  const { data: summary } = useObjectSummary(personaId, "Risk", riskId);
  const { data: timeline } = useObjectTimeline(personaId, "Risk", riskId);

  if (!risk) {
    return <div className="empty-state">Loading risk...</div>;
  }

  const linkedControls = controlsForRisk(controls ?? [], relationships ?? [], riskId);
  const linkedObligations = obligationsForControls(obligations ?? [], relationships ?? [], linkedControls.map((item) => item.id));
  const relatedFindings = (findings ?? []).filter((item) => item.risk === risk.title);
  const findingIds = new Set(relatedFindings.map((item) => item.id));
  const relatedIssues = (issues ?? []).filter((item) => findingIds.has(item.sourceId));
  const issueIds = new Set(relatedIssues.map((item) => item.id));
  const relatedActions = (actionPlans ?? []).filter((item) => issueIds.has(item.issueId));
  const relatedTasks = (tasks ?? []).filter((task) => task.description.toLowerCase().includes("duplicate invoice") || task.objectId === riskId);

  return (
    <div className="content-page">
      <ObjectDetailShell
        title={risk.title}
        subtitle="Platform risk object"
        status={risk.exposure}
        children={{
          overview: (
            <div className="control-detail" data-testid="risk-detail">
              <div className="detail-heading">
                <div>
                  <p className="eyebrow">Platform risk object</p>
                  <h2>{risk.title}</h2>
                </div>
                <span className="status warning">{risk.exposure}</span>
              </div>
              <p>{risk.description}</p>
              <div className="metadata-grid">
                <Meta icon={<UserRound size={16} />} label="Owner" value={risk.ownerName} />
                <Meta icon={<Landmark size={16} />} label="Business unit" value={risk.businessUnit} />
                <Meta icon={<Gauge size={16} />} label="Residual score" value={String(risk.residualScore)} />
                <Meta icon={<AlertTriangle size={16} />} label="Trend" value={risk.trend} />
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
            <div className="impact-grid two" data-testid="risk-relationships-panel">
              <ImpactColumn title="Mitigating Controls" items={linkedControls.map((item) => [item.title, item.effectiveness, item.frequency])} />
              <ImpactColumn title="Covered Obligations" items={linkedObligations.map((item) => [item.title, item.coverage, item.domain])} />
            </div>
          ),
          evidence: (
            <div className="record-list" data-testid="risk-evidence-panel">
              {linkedControls.map((item) => (
                <div className="record-card" key={item.id}>
                  <strong>{item.title}</strong>
                  <p>{item.description}</p>
                  <small>{item.effectiveness} · {item.relationshipCount} relationships</small>
                </div>
              ))}
              {linkedControls.length === 0 ? <EmptyState text="No evidence-bearing controls linked to this risk." /> : null}
            </div>
          ),
          timeline: <Timeline events={timeline ?? []} empty="No events yet for the selected risk." />,
          workflow: (
            <div className="record-list" data-testid="risk-workflow-panel">
              <div className="data-card">
                <ShieldCheck size={20} />
                <div>
                  <strong>{linkedControls.length} controls mitigating this risk</strong>
                  <p>{relatedTasks.length} active workflow tasks are connected to duplicate payment risk validation.</p>
                </div>
              </div>
              {relatedTasks.map((task) => (
                <div className="task-item" key={task.id}>
                  <div>
                    <strong>{task.title}</strong>
                    <p>{task.description}</p>
                    <small>{task.assignee} · {task.status} · due {task.dueAt}</small>
                  </div>
                  <span className="status">{task.priority}</span>
                </div>
              ))}
            </div>
          ),
          issues: (
            <div className="record-list" data-testid="risk-issues-panel">
              {relatedIssues.length === 0 ? <EmptyState text="No issues linked to this risk." /> : null}
              {relatedIssues.map((issue) => (
                <div className="issue-row" key={issue.id}>
                  <div>
                    <strong>{issue.title}</strong>
                    <p>{issue.description}</p>
                    <small>{issue.owner} · {issue.status}</small>
                    {relatedActions.filter((action) => action.issueId === issue.id).map((action) => (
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

function controlsForRisk(controls: Control[], relationships: Relationship[], riskId: string) {
  const ids = new Set(
    relationships
      .filter((rel) => rel.status === "Active" && rel.sourceType === "Risk" && rel.sourceId === riskId && rel.targetType === "Control")
      .map((rel) => rel.targetId)
  );
  return controls.filter((item) => ids.has(item.id));
}

function obligationsForControls(obligations: Obligation[], relationships: Relationship[], controlIds: string[]) {
  const controls = new Set(controlIds);
  const ids = new Set(
    relationships
      .filter((rel) => rel.status === "Active" && rel.sourceType === "Control" && controls.has(rel.sourceId) && rel.targetType === "Obligation")
      .map((rel) => rel.targetId)
  );
  return obligations.filter((item) => ids.has(item.id));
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
