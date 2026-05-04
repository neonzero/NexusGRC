import { useParams } from "react-router-dom";
import type { ReactNode } from "react";
import { Siren, UserRound, Landmark, AlertTriangle, ListChecks, Activity, Database, Clock, Calendar, ShieldCheck } from "lucide-react";
import { ObjectDetailShell } from "../components/ObjectDetailShell";
import {
  useActionPlans,
  useFindings,
  useIssues,
  useObjectSummary,
  useObjectTimeline,
  useTasks
} from "../hooks/useApi";
import type { ActionPlan, Finding, Task } from "../api";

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

export function IssueDetailPage({ personaId }: { personaId: string }) {
  const { id } = useParams<{ id: string }>();
  const issueId = id ?? "iss-duplicate-remediation";

  const { data: issues } = useIssues(personaId);
  const { data: findings } = useFindings(personaId);
  const { data: actionPlans } = useActionPlans(personaId);
  const { data: tasks } = useTasks(personaId);
  const { data: summary } = useObjectSummary(personaId, "Issue", issueId);
  const { data: timeline } = useObjectTimeline(personaId, "Issue", issueId);

  const selectedIssue = issues?.find(i => i.id === issueId);

  if (!selectedIssue) {
    return <div className="empty-state">Loading issue...</div>;
  }

  const linkedFinding = findings?.find(f => f.id === selectedIssue.sourceId);
  const relatedActions = actionPlans?.filter(a => a.issueId === issueId);
  const relatedTasks = tasks?.filter(t => t.objectId === issueId || t.description.toLowerCase().includes("remediation"));

  return (
    <div className="content-page">
      <ObjectDetailShell
        title={selectedIssue.title}
        subtitle="Remediation issue"
        status={`${selectedIssue.severity} · ${selectedIssue.status}`}
        children={{
          overview: (
            <div className="control-detail" data-testid="issue-detail">
              <div className="detail-heading">
                <div>
                  <p className="eyebrow">Remediation issue</p>
                  <h2>{selectedIssue.title}</h2>
                </div>
                <span className="status danger">{selectedIssue.severity}</span>
              </div>
              <p>{selectedIssue.description}</p>
              <div className="metadata-grid">
                <Meta icon={<UserRound size={16} />} label="Owner" value={selectedIssue.owner} />
                <Meta icon={<Landmark size={16} />} label="Business unit" value={selectedIssue.businessUnit} />
                <Meta icon={<AlertTriangle size={16} />} label="Status" value={selectedIssue.status} />
                <Meta icon={<ShieldCheck size={16} />} label="Region" value={selectedIssue.region} />
              </div>
              <div className="metadata-grid">
                <Meta icon={<Calendar size={16} />} label="Due date" value={selectedIssue.dueAt} />
                <Meta icon={<Siren size={16} />} label="Severity" value={selectedIssue.severity} />
              </div>
              {summary && (
                <div className="metadata-grid">
                  <Meta icon={<ListChecks size={16} />} label="Action plans" value={String(relatedActions?.length ?? 0)} />
                  <Meta icon={<Activity size={16} />} label="Timeline events" value={String(summary.eventCount)} />
                  <Meta icon={<Database size={16} />} label="Object ID" value={summary.id} />
                </div>
              )}
            </div>
          ),
          relationships: (
            <div className="impact-grid two" data-testid="issue-relationships-panel">
              {linkedFinding && (
                <div className="impact-column">
                  <h3>Source Finding</h3>
                  <div className="impact-item">
                    <strong>{linkedFinding.title}</strong>
                    <span>{linkedFinding.severity}</span>
                    <span>{linkedFinding.status}</span>
                  </div>
                </div>
              )}
              {relatedActions && relatedActions.length > 0 && (
                <div className="impact-column">
                  <h3>Action Plans</h3>
                  {relatedActions.map(action => (
                    <div key={action.id} className="impact-item">
                      <strong>{action.title}</strong>
                      <span>{action.status}</span>
                      <span>{action.dueAt}</span>
                    </div>
                  ))}
                </div>
              )}
            </div>
          ),
          evidence: (
            <div className="record-list" data-testid="issue-evidence-panel">
              <div className="data-card">
                <ListChecks size={20} />
                <div>
                  <strong>Remediation Evidence</strong>
                  <p>Supporting documentation and completion evidence for remediation activities.</p>
                </div>
              </div>
              {relatedActions?.map(action => (
                <div className="record-card" key={action.id}>
                  <strong>{action.title}</strong>
                  <p>{action.description}</p>
                  <small>{action.owner} · {action.status} · due {action.dueAt}</small>
                  <span className="status">{action.status}</span>
                </div>
              ))}
            </div>
          ),
          timeline: <Timeline events={timeline ?? []} empty="No events yet for this issue." />,
          workflow: (
            <div className="record-list" data-testid="issue-workflow-panel">
              <div className="data-card">
                <Clock size={20} />
                <div>
                  <strong>Remediation Workflow</strong>
                  <p>{relatedTasks?.length ?? 0} tasks tracking remediation progress for this issue.</p>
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
            <div className="record-list" data-testid="issue-actions-panel">
              {relatedActions?.length === 0 ? <EmptyState text="No action plans created for this issue." /> : null}
              {relatedActions?.map(action => (
                <div key={action.id} className="record-card">
                  <div className="record-main">
                    <div>
                      <strong>{action.title}</strong>
                      <p>{action.description}</p>
                      <small>{action.owner} · {action.status} · due {action.dueAt}</small>
                    </div>
                    <span className="status">{action.status}</span>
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