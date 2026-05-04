import { useParams } from "react-router-dom";
import type { ReactNode } from "react";
import { Landmark, ShieldCheck, GitBranch, Activity, Database, AlertTriangle, FileSearch, Globe, Scale } from "lucide-react";
import { ObjectDetailShell } from "../components/ObjectDetailShell";
import {
  useControls,
  useIssues,
  useObjectSummary,
  useObjectTimeline,
  useObligations,
  useRelationships
} from "../hooks/useApi";
import type { Control, Issue, Relationship } from "../api";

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

export function ObligationDetailPage({ personaId }: { personaId: string }) {
  const { id } = useParams<{ id: string }>();
  const obligationId = id ?? "obl-antifraud";

  const { data: obligations } = useObligations(personaId);
  const { data: relationships } = useRelationships(personaId);
  const { data: controls } = useControls(personaId);
  const { data: issues } = useIssues(personaId);
  const { data: summary } = useObjectSummary(personaId, "Obligation", obligationId);
  const { data: timeline } = useObjectTimeline(personaId, "Obligation", obligationId);

  const selectedObligation = obligations?.find(o => o.id === obligationId);

  if (!selectedObligation) {
    return <div className="empty-state">Loading obligation...</div>;
  }

  const linkedControls = controlsForObligation(controls ?? [], relationships ?? [], obligationId);
  const relatedIssues = issues?.filter(i => i.sourceId === obligationId && i.sourceType === "Obligation");

  return (
    <div className="content-page">
      <ObjectDetailShell
        title={selectedObligation.title}
        subtitle="Compliance obligation"
        status={selectedObligation.coverage}
        children={{
          overview: (
            <div className="control-detail" data-testid="obligation-detail">
              <div className="detail-heading">
                <div>
                  <p className="eyebrow">Compliance obligation</p>
                  <h2>{selectedObligation.title}</h2>
                </div>
                <span className={`status ${selectedObligation.coverage === "At risk" || selectedObligation.coverage === "Gap" ? "danger" : "ok"}`}>
                  {selectedObligation.coverage}
                </span>
              </div>
              <p>{selectedObligation.requirement}</p>
              <div className="metadata-grid">
                <Meta icon={<Scale size={16} />} label="Source" value={selectedObligation.source} />
                <Meta icon={<Landmark size={16} />} label="Domain" value={selectedObligation.domain} />
                <Meta icon={<Globe size={16} />} label="Jurisdiction" value={selectedObligation.jurisdiction} />
                <Meta icon={<ShieldCheck size={16} />} label="Status" value={selectedObligation.status} />
              </div>
              {summary && (
                <div className="metadata-grid">
                  <Meta icon={<GitBranch size={16} />} label="Relationships" value={String(summary.relationshipCount)} />
                  <Meta icon={<Activity size={16} />} label="Timeline events" value={String(summary.eventCount)} />
                  <Meta icon={<Database size={16} />} label="Object ID" value={summary.id} />
                </div>
              )}
            </div>
          ),
          relationships: (
            <div className="impact-grid two" data-testid="obligation-relationships-panel">
              <div className="impact-column">
                <h3>Satisfying Controls ({linkedControls.length})</h3>
                {linkedControls.map(control => (
                  <div key={control.id} className="impact-item">
                    <strong>{control.title}</strong>
                    <span>{control.effectiveness}</span>
                    <span>{control.frequency}</span>
                  </div>
                ))}
                {linkedControls.length === 0 && <EmptyState text="No controls mapped to satisfy this obligation." />}
              </div>
              <div className="impact-column">
                <h3>Coverage Analysis</h3>
                <div className="impact-item">
                  <strong>Current Coverage</strong>
                  <span>{selectedObligation.coverage}</span>
                  <span>{linkedControls.length} control(s)</span>
                </div>
                {selectedObligation.coverage === "At risk" && (
                  <div className="impact-item">
                    <strong>Gap Status</strong>
                    <span className="status danger">Action Required</span>
                    <span>New control mapping needed</span>
                  </div>
                )}
              </div>
            </div>
          ),
          evidence: (
            <div className="record-list" data-testid="obligation-evidence-panel">
              <div className="data-card">
                <FileSearch size={20} />
                <div>
                  <strong>Compliance Evidence</strong>
                  <p>Control testing evidence and compliance documentation for this obligation.</p>
                </div>
              </div>
              {linkedControls.map(control => (
                <div className="record-card" key={control.id}>
                  <strong>{control.title}</strong>
                  <p>{control.description}</p>
                  <small>{control.effectiveness} · {control.automation}</small>
                  <span className="status">{control.effectiveness}</span>
                </div>
              ))}
            </div>
          ),
          timeline: <Timeline events={timeline ?? []} empty="No events yet for this obligation." />,
          workflow: (
            <div className="record-list" data-testid="obligation-workflow-panel">
              <div className="data-card">
                <AlertTriangle size={20} />
                <div>
                  <strong>Compliance Management</strong>
                  <p>{relatedIssues?.length ?? 0} open issues for this obligation require attention.</p>
                </div>
              </div>
              {relatedIssues?.map(issue => (
                <div className="issue-row" key={issue.id}>
                  <div>
                    <strong>{issue.title}</strong>
                    <p>{issue.description}</p>
                    <small>{issue.owner} · {issue.status} · due {issue.dueAt}</small>
                  </div>
                  <span className="status danger">{issue.severity}</span>
                </div>
              ))}
            </div>
          ),
          issues: (
            <div className="record-list" data-testid="obligation-issues-panel">
              {relatedIssues?.length === 0 ? <EmptyState text="No issues raised for this obligation." /> : null}
              {relatedIssues?.map(issue => (
                <div key={issue.id} className="issue-row">
                  <div>
                    <strong>{issue.title}</strong>
                    <p>{issue.description}</p>
                    <small>{issue.owner} · {issue.status} · due {issue.dueAt}</small>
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

function controlsForObligation(controls: Control[], relationships: Relationship[], obligationId: string) {
  const ids = new Set(
    relationships
      .filter(rel =>
        rel.status === "Active" &&
        rel.sourceType === "Control" &&
        rel.targetType === "Obligation" &&
        rel.targetId === obligationId
      )
      .map(rel => rel.sourceId)
  );
  return controls.filter(item => ids.has(item.id));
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