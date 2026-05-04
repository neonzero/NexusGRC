import {
  Activity,
  AlertTriangle,
  ArrowRight,
  BarChart3,
  CheckCircle2,
  ClipboardCheck,
  Database,
  Download,
  FilePlus2,
  FileSearch,
  Fingerprint,
  Gauge,
  GitBranch,
  Landmark,
  Link2,
  ListChecks,
  Lock,
  PlusCircle,
  RefreshCw,
  Search,
  ShieldCheck,
  Siren,
  UploadCloud,
  UserRound,
  Workflow
} from "lucide-react";
import { useCallback, useEffect, useMemo, useState } from "react";
import type { ReactNode } from "react";
import { useLocation, useNavigate, Routes, Route } from "react-router-dom";
import { ControlDetailPage } from "./pages/ControlDetailPage";
import { RiskDetailPage } from "./pages/RiskDetailPage";
import { FindingDetailPage } from "./pages/FindingDetailPage";
import { IssueDetailPage } from "./pages/IssueDetailPage";
import { ObligationDetailPage } from "./pages/ObligationDetailPage";
import { AuditTestDetailPage } from "./pages/AuditTestDetailPage";
import { EvidenceDetailPage } from "./pages/EvidenceDetailPage";
import {
  ActionPlan,
  ApiError,
  AuditEngagement,
  AuditTest,
  Control,
  ControlImpact,
  Dashboard,
  EventRecord,
  Evidence,
  EvidenceURL,
  Finding,
  Issue,
  ObjectSummary,
  Obligation,
  Persona,
  PolicyDecision,
  RCSA,
  Relationship,
  Risk,
  Task,
  apiGet,
  apiPatch,
  apiPost,
  login
} from "./api";

type ViewKey =
  | "command"
  | "tasks"
  | "controls"
  | "compliance"
  | "evidence"
  | "audit"
  | "issues"
  | "relationships"
  | "events"
  | "dataops";

type LoadState = {
  dashboard: Dashboard | null;
  tasks: Task[];
  risks: Risk[];
  controls: Control[];
  obligations: Obligation[];
  relationships: Relationship[];
  evidence: Evidence[];
  engagements: AuditEngagement[];
  auditTests: AuditTest[];
  findings: Finding[];
  issues: Issue[];
  actions: ActionPlan[];
  events: EventRecord[];
  rcsa: RCSA[];
  policyDecisions: PolicyDecision[];
  impact: ControlImpact | null;
  objectSummary: ObjectSummary | null;
  objectTimeline: EventRecord[];
};

const emptyLoadState: LoadState = {
  dashboard: null,
  tasks: [],
  risks: [],
  controls: [],
  obligations: [],
  relationships: [],
  evidence: [],
  engagements: [],
  auditTests: [],
  findings: [],
  issues: [],
  actions: [],
  events: [],
  rcsa: [],
  policyDecisions: [],
  impact: null,
  objectSummary: null,
  objectTimeline: []
};

const demoControlId = "ctrl-duplicate-invoice";
const demoRCSAId = "rcsa-duplicate";
const demoAuditTestId = "test-duplicate";
const reportingObligationId = "obl-reporting";

const viewMeta: Record<ViewKey, { title: string; eyebrow: string }> = {
  command: { title: "Executive Command Center", eyebrow: "Vendor Payment Management" },
  tasks: { title: "Task Inbox And RCSA", eyebrow: "Workflow execution" },
  controls: { title: "Risks And Controls", eyebrow: "Shared object workspace" },
  compliance: { title: "Compliance Obligations", eyebrow: "Coverage and mapping" },
  evidence: { title: "Evidence Vault", eyebrow: "Metadata, reuse and access" },
  audit: { title: "Audit Testing", eyebrow: "Engagement and test execution" },
  issues: { title: "Findings, Issues And Actions", eyebrow: "Remediation lifecycle" },
  relationships: { title: "Relationship Graph", eyebrow: "Impact traversal" },
  events: { title: "Events And Policy Decisions", eyebrow: "Ledger and authorization" },
  dataops: { title: "Data Operations", eyebrow: "Import, export and reset" }
};

const pathByView: Record<ViewKey, string> = {
  command: "/",
  tasks: "/tasks",
  controls: "/controls",
  compliance: "/compliance",
  evidence: "/evidence",
  audit: "/audit",
  issues: "/issues",
  relationships: "/relationships",
  events: "/events",
  dataops: "/dataops"
};

const viewByPath: Record<string, ViewKey> = {
  "/": "command",
  "/tasks": "tasks",
  "/controls": "controls",
  "/compliance": "compliance",
  "/evidence": "evidence",
  "/audit": "audit",
  "/issues": "issues",
  "/relationships": "relationships",
  "/events": "events",
  "/dataops": "dataops"
};

export function App() {
  const navigate = useNavigate();
  const location = useLocation();
  const [activeView, setActiveViewState] = useState<ViewKey>(viewByPath[location.pathname] ?? "command");
  const setActiveView = useCallback((view: ViewKey) => {
    setActiveViewState(view);
    navigate(pathByView[view]);
  }, [navigate]);
  useEffect(() => {
    const view = viewByPath[location.pathname];
    if (view) setActiveViewState(view);
    window.scrollTo({ top: 0, left: 0 });
  }, [location.pathname]);
  const [personas, setPersonas] = useState<Persona[]>([]);
  const [personaId, setPersonaId] = useState("usr-admin");
  const [state, setState] = useState<LoadState>(emptyLoadState);
  const [searchQuery, setSearchQuery] = useState("duplicate");
  const [searchResults, setSearchResults] = useState<Array<Record<string, string>>>([]);
  const [selectedControlId, setSelectedControlId] = useState(demoControlId);
  const [selectedRiskId, setSelectedRiskId] = useState("risk-duplicate");
  const [selectedObligationId, setSelectedObligationId] = useState("obl-antifraud");
  const [selectedEvidenceId, setSelectedEvidenceId] = useState("ev-duplicate-report");
  const [selectedAuditTestId, setSelectedAuditTestId] = useState(demoAuditTestId);
  const [selectedIssueId, setSelectedIssueId] = useState("");
  const [selectedActionId, setSelectedActionId] = useState("");
  const [formTitle, setFormTitle] = useState("Vendor bank account change review");
  const [formDescription, setFormDescription] = useState("Created from the MVP prototype during validation.");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [exportSummary, setExportSummary] = useState<string | null>(null);
  const [importSummary, setImportSummary] = useState<string | null>(null);

  const persona = useMemo(
    () => personas.find((item) => item.id === personaId) ?? personas[0],
    [personaId, personas]
  );

  const load = useCallback(async () => {
    setError(null);
    const [
      dashboard,
      tasks,
      risks,
      controls,
      obligations,
      relationships,
      evidence,
      engagements,
      auditTests,
      findings,
      issues,
      actions,
      events,
      rcsa,
      policyDecisions,
      impact,
      objectSummary,
      objectTimeline,
      results
    ] = await Promise.all([
      apiGet<Dashboard>("/dashboard/executive", personaId),
      apiGet<Task[]>("/tasks", personaId),
      apiGet<Risk[]>("/risks", personaId),
      apiGet<Control[]>("/controls", personaId),
      apiGet<Obligation[]>("/obligations", personaId),
      apiGet<Relationship[]>("/relationships", personaId),
      apiGet<Evidence[]>("/evidence", personaId),
      apiGet<AuditEngagement[]>("/audit-engagements", personaId),
      apiGet<AuditTest[]>("/audit-tests", personaId),
      apiGet<Finding[]>("/findings", personaId),
      apiGet<Issue[]>("/issues", personaId),
      apiGet<ActionPlan[]>("/action-plans", personaId),
      apiGet<EventRecord[]>("/events", personaId),
      apiGet<RCSA[]>("/rcsa", personaId),
      apiGet<PolicyDecision[]>("/policy-decisions", personaId),
      apiGet<ControlImpact>(`/controls/${selectedControlId}/impact`, personaId),
      apiGet<ObjectSummary>(`/objects/Control/${selectedControlId}/summary`, personaId),
      apiGet<EventRecord[]>(`/objects/Control/${selectedControlId}/timeline`, personaId),
      apiGet<Array<Record<string, string>>>(`/search?q=${encodeURIComponent(searchQuery)}`, personaId)
    ]);
    setState({
      dashboard,
      tasks,
      risks,
      controls,
      obligations,
      relationships,
      evidence,
      engagements,
      auditTests,
      findings,
      issues,
      actions,
      events,
      rcsa,
      policyDecisions,
      impact,
      objectSummary,
      objectTimeline
    });
    setSearchResults(results);
    setSelectedIssueId((current) => current || issues[0]?.id || "");
    setSelectedActionId((current) => current || actions[0]?.id || "");
  }, [personaId, searchQuery, selectedControlId]);

  useEffect(() => {
    apiGet<Persona[]>("/auth/personas", "usr-admin")
      .then((items) => {
        setPersonas(items);
        if (!items.some((item) => item.id === personaId) && items[0]) {
          setPersonaId(items[0].id);
        }
      })
      .catch((err) => setError(err.message));
  }, []);

  useEffect(() => {
    login(personaId).catch((err) => setError(err.message));
  }, [personaId]);

  useEffect(() => {
    load().catch((err) => setError(err.message));
  }, [load]);

  const runAction = async (label: string, action: () => Promise<unknown>, after?: () => void) => {
    setBusy(true);
    setError(null);
    setNotice(null);
    try {
      await action();
      after?.();
      setNotice(label);
      await load();
    } catch (err) {
      let message = "Action failed";
      if (err instanceof ApiError) {
        message = `${err.status}: ${err.message}`;
      } else if (err instanceof Error) {
        message = err.message;
      }
      await load().catch(() => undefined);
      setError(message);
    } finally {
      setBusy(false);
    }
  };

  const selectedControl = state.controls.find((item) => item.id === selectedControlId) ?? state.controls[0];
  const selectedRisk = state.risks.find((item) => item.id === selectedRiskId) ?? state.risks[0];
  const selectedObligation = state.obligations.find((item) => item.id === selectedObligationId) ?? state.obligations[0];
  const selectedEvidence = state.evidence.find((item) => item.id === selectedEvidenceId) ?? state.evidence[0];
  const selectedAuditTest = state.auditTests.find((item) => item.id === selectedAuditTestId) ?? state.auditTests[0];
  const selectedIssue = state.issues.find((item) => item.id === selectedIssueId) ?? state.issues[0];
  const selectedAction = state.actions.find((item) => item.id === selectedActionId) ?? state.actions[0];
  const openTask = state.tasks.find((item) => item.status === "Open") ?? state.tasks[0];
  const pendingRelationship = state.relationships.find((item) => item.status === "Pending");
  const meta = viewMeta[activeView];

  const navigation: Array<{ id: ViewKey; label: string; icon: ReactNode; count?: number }> = [
    { id: "command", label: "Command", icon: <BarChart3 size={18} /> },
    { id: "tasks", label: "Tasks", icon: <Workflow size={18} />, count: state.tasks.filter((item) => item.status === "Open").length },
    { id: "controls", label: "Risks & Controls", icon: <ShieldCheck size={18} /> },
    { id: "compliance", label: "Compliance", icon: <Landmark size={18} /> },
    { id: "evidence", label: "Evidence", icon: <UploadCloud size={18} /> },
    { id: "audit", label: "Audit", icon: <FileSearch size={18} />, count: state.auditTests.filter((item) => item.status !== "Completed").length },
    { id: "issues", label: "Issues", icon: <AlertTriangle size={18} />, count: state.issues.filter((item) => item.status !== "Closed").length },
    { id: "relationships", label: "Graph", icon: <GitBranch size={18} /> },
    { id: "events", label: "Events", icon: <Activity size={18} /> },
    { id: "dataops", label: "Data Ops", icon: <Database size={18} /> }
  ];

  const resetDemo = () =>
    runAction("Demo dataset restored", () => apiPost("/demo/reset", personaId), () => {
      setSelectedControlId(demoControlId);
      setSelectedRiskId("risk-duplicate");
      setSelectedObligationId("obl-antifraud");
      setSelectedEvidenceId("ev-duplicate-report");
      setSelectedAuditTestId(demoAuditTestId);
      setSelectedIssueId("");
      setSelectedActionId("");
      setImportSummary(null);
      setExportSummary(null);
    });

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand">
          <div className="brand-mark">
            <ShieldCheck size={24} />
          </div>
          <div>
            <strong>NexusGRC</strong>
            <span>Unified control plane</span>
          </div>
        </div>

        <nav className="nav-list" aria-label="Primary">
          {navigation.map((item) => (
            <button
              key={item.id}
              type="button"
              data-testid={`nav-${item.id}`}
              className={`nav-item ${activeView === item.id ? "active" : ""}`}
              onClick={() => setActiveView(item.id)}
            >
              {item.icon}
              <span>{item.label}</span>
              {item.count ? <strong className="nav-count">{item.count}</strong> : null}
            </button>
          ))}
        </nav>

        <button type="button" className="task-widget" onClick={() => setActiveView("tasks")}>
          <span>Open work</span>
          <strong>{state.tasks.filter((item) => item.status === "Open").length}</strong>
          {state.tasks.filter((item) => item.status === "Open").slice(0, 2).map((task) => (
            <small key={task.id}>{task.title}</small>
          ))}
        </button>

        <div className="persona-card">
          <label htmlFor="persona">Persona</label>
          <select
            id="persona"
            data-testid="persona-select"
            value={personaId}
            onChange={(event) => setPersonaId(event.target.value)}
          >
            {personas.map((item) => (
              <option key={item.id} value={item.id}>
                {item.persona}
              </option>
            ))}
          </select>
          {persona && (
            <div className="persona-meta">
              <UserRound size={16} />
              <span>{persona.name}</span>
              <small>
                {persona.role} · {persona.region}
              </small>
            </div>
          )}
        </div>
      </aside>

      <main className="main">
        <header className="topbar">
          <div>
            <p className="eyebrow">{meta.eyebrow}</p>
            <h1 data-testid="view-title">{meta.title}</h1>
          </div>
          <div className="topbar-actions">
            <button className="icon-button" aria-label="Refresh data" title="Refresh data" disabled={busy} onClick={() => load()}>
              <RefreshCw size={18} />
            </button>
            <button className="secondary-button" disabled={busy} onClick={resetDemo}>
              <RefreshCw size={17} />
              Reset Demo
            </button>
            <button
              className="primary-button"
              data-testid="submit-rcsa"
              disabled={busy}
              onClick={() => runAction("RCSA submitted and risk exposure updated", () => apiPost(`/rcsa/${state.rcsa[0]?.id ?? demoRCSAId}/submit`, personaId))}
            >
              <ClipboardCheck size={17} />
              Submit RCSA
            </button>
            <button
              className="danger-button"
              data-testid="fail-audit-test"
              disabled={busy}
              onClick={() => runAction("Audit test failed; finding, issue and action plan created", () => apiPost(`/audit-tests/${selectedAuditTest?.id ?? demoAuditTestId}/fail`, personaId))}
            >
              <Siren size={17} />
              Fail Audit Test
            </button>
          </div>
        </header>

        {(notice || error) && (
          <div className={error ? "toast error" : "toast success"} data-testid="toast">
            {error ? <AlertTriangle size={18} /> : <CheckCircle2 size={18} />}
            <span>{error ?? notice}</span>
          </div>
        )}

        <Routes>
          <Route path="/controls/:id" element={<ControlDetailPage personaId={personaId} />} />
          <Route path="/risks/:id" element={<RiskDetailPage personaId={personaId} />} />
          <Route path="/findings/:id" element={<FindingDetailPage personaId={personaId} />} />
          <Route path="/issues/:id" element={<IssueDetailPage personaId={personaId} />} />
          <Route path="/obligations/:id" element={<ObligationDetailPage personaId={personaId} />} />
          <Route path="/audit-tests/:id" element={<AuditTestDetailPage personaId={personaId} />} />
          <Route path="/evidence/:id" element={<EvidenceDetailPage personaId={personaId} />} />
          <Route path="*" element={(
            <>
        {activeView === "command" && (
          <CommandCenter
            state={state}
            setActiveView={setActiveView}
            setPersonaId={setPersonaId}
            submitRCSA={() => runAction("RCSA submitted and risk exposure updated", () => apiPost(`/rcsa/${state.rcsa[0]?.id ?? demoRCSAId}/submit`, personaId))}
            failAudit={() => runAction("Audit test failed; finding, issue and action plan created", () => apiPost(`/audit-tests/${selectedAuditTest?.id ?? demoAuditTestId}/fail`, personaId))}
          />
        )}

        {activeView === "tasks" && (
          <TasksView
            tasks={state.tasks}
            rcsa={state.rcsa}
            busy={busy}
            completeTask={(task) => runAction("Task completed", () => apiPost(`/tasks/${task.id}/complete`, personaId))}
            submitRCSA={(item) => runAction("RCSA submitted and risk exposure updated", () => apiPost(`/rcsa/${item.id}/submit`, personaId))}
          />
        )}

        {activeView === "controls" && (
          <RisksControlsView
            risks={state.risks}
            controls={state.controls}
            impact={state.impact}
            objectSummary={state.objectSummary}
            objectTimeline={state.objectTimeline}
            selectedRisk={selectedRisk}
            selectedControl={selectedControl}
            setSelectedRiskId={setSelectedRiskId}
            setSelectedControlId={setSelectedControlId}
            formTitle={formTitle}
            setFormTitle={setFormTitle}
            formDescription={formDescription}
            setFormDescription={setFormDescription}
            busy={busy}
            createRisk={() => runAction("Risk created", () => apiPost("/risks", personaId, { title: formTitle, description: formDescription, category: "Payment Risk", inherentScore: 14, residualScore: 9 }))}
            createControl={() => runAction("Control created", () => apiPost("/controls", personaId, { title: formTitle, description: formDescription, type: "Preventive", frequency: "Monthly", automation: "Manual" }))}
            updateRisk={() => selectedRisk && runAction("Risk status updated", () => apiPatch(`/risks/${selectedRisk.id}`, personaId, { status: "Monitored" }))}
            updateControl={() => selectedControl && runAction("Control effectiveness updated", () => apiPatch(`/controls/${selectedControl.id}`, personaId, { status: "Active", effectiveness: "Mostly effective" }))}
          />
        )}

        {activeView === "compliance" && (
          <ComplianceView
            obligations={state.obligations}
            relationships={state.relationships}
            selectedObligation={selectedObligation}
            setSelectedObligationId={setSelectedObligationId}
            selectedControl={selectedControl}
            formTitle={formTitle}
            setFormTitle={setFormTitle}
            formDescription={formDescription}
            setFormDescription={setFormDescription}
            pendingRelationship={pendingRelationship}
            busy={busy}
            createObligation={() => runAction("Obligation created", () => apiPost("/obligations", personaId, { title: formTitle, requirement: formDescription, source: "Internal Standard", domain: "Finance Controls", jurisdiction: "Global" }))}
            createGap={() => runAction("Compliance gap created", () => apiPost(`/obligations/${selectedObligation?.id ?? reportingObligationId}/gap`, personaId))}
            createMapping={() => runAction("Pending relationship created", () => apiPost("/relationships", personaId, { sourceType: "Control", sourceId: selectedControl?.id ?? demoControlId, targetType: "Obligation", targetId: selectedObligation?.id ?? reportingObligationId, relationshipType: "Satisfies", metadata: { source: "compliance-workspace" } }))}
            approveMapping={() => pendingRelationship && runAction("Relationship approved", () => apiPost(`/relationships/${pendingRelationship.id}/approve`, personaId))}
          />
        )}

        {activeView === "evidence" && (
          <EvidenceView
            evidence={state.evidence}
            selectedEvidence={selectedEvidence}
            setSelectedEvidenceId={setSelectedEvidenceId}
            formTitle={formTitle}
            setFormTitle={setFormTitle}
            formDescription={formDescription}
            setFormDescription={setFormDescription}
            busy={busy}
            createEvidence={() => runAction("Evidence metadata created", () => apiPost("/evidence", personaId, { title: formTitle, description: formDescription, fileName: "mvp-evidence.pdf", sensitivity: "Internal" }))}
            issueUploadURL={() => selectedEvidence && runAction("Evidence upload URL issued", async () => {
              const result = await apiPost<EvidenceURL>(`/evidence/${selectedEvidence.id}/upload-url`, personaId);
              setNotice(`${result.method} ${result.uploadUrl}`);
            })}
            issueDownloadURL={() => selectedEvidence && runAction("Evidence download URL issued and access logged", async () => {
              const result = await apiPost<EvidenceURL>(`/evidence/${selectedEvidence.id}/download-url`, personaId);
              setNotice(`${result.method} ${result.downloadUrl}`);
            })}
            reuseEvidence={() => selectedEvidence && runAction("Evidence reused for audit testing", () => apiPost(`/evidence/${selectedEvidence.id}/reuse`, personaId))}
          />
        )}

        {activeView === "audit" && (
          <AuditView
            engagements={state.engagements}
            auditTests={state.auditTests}
            selectedAuditTest={selectedAuditTest}
            setSelectedAuditTestId={setSelectedAuditTestId}
            selectedControl={selectedControl}
            formTitle={formTitle}
            setFormTitle={setFormTitle}
            formDescription={formDescription}
            setFormDescription={setFormDescription}
            busy={busy}
            createEngagement={() => runAction("Audit engagement created", () => apiPost("/audit-engagements", personaId, { title: formTitle, scope: formDescription, riskBasedReason: "Risk-based planning from current control health." }))}
            createAuditTest={() => runAction("Audit test created", () => apiPost("/audit-tests", personaId, { title: formTitle, engagementId: state.engagements[0]?.id ?? "eng-vendor", controlId: selectedControl?.id ?? demoControlId, procedure: formDescription, requestedEvidence: "Exception report, remediation notes and control attestation." }))}
            failAudit={() => runAction("Audit test failed; finding, issue and action plan created", () => apiPost(`/audit-tests/${selectedAuditTest?.id ?? demoAuditTestId}/fail`, personaId))}
          />
        )}

        {activeView === "issues" && (
          <IssuesView
            findings={state.findings}
            issues={state.issues}
            actions={state.actions}
            selectedIssue={selectedIssue}
            selectedAction={selectedAction}
            setSelectedIssueId={setSelectedIssueId}
            setSelectedActionId={setSelectedActionId}
            busy={busy}
            closeIssue={() => selectedIssue && runAction("Issue closed", () => apiPatch(`/issues/${selectedIssue.id}`, personaId, { status: "Closed" }))}
            completeAction={() => selectedAction && runAction("Action plan completed", () => apiPatch(`/action-plans/${selectedAction.id}`, personaId, { status: "Completed" }))}
            completeTask={() => openTask && runAction("Task completed", () => apiPost(`/tasks/${openTask.id}/complete`, personaId))}
          />
        )}

        {activeView === "relationships" && (
          <RelationshipsView relationships={state.relationships} impact={state.impact} approveMapping={() => pendingRelationship && runAction("Relationship approved", () => apiPost(`/relationships/${pendingRelationship.id}/approve`, personaId))} busy={busy} pendingRelationship={pendingRelationship} />
        )}

        {activeView === "events" && (
          <EventsView
            events={state.events}
            policyDecisions={state.policyDecisions}
            searchQuery={searchQuery}
            setSearchQuery={setSearchQuery}
            searchResults={searchResults}
            runSearch={() => load().catch((err) => setError(err.message))}
            abacProbe={() => runAction("ABAC probe completed", () => apiGet("/findings/fnd-region-b", personaId))}
            busy={busy}
          />
        )}

        {activeView === "dataops" && (
          <DataOpsView
            importSummary={importSummary}
            exportSummary={exportSummary}
            busy={busy}
            resetDemo={resetDemo}
            importControls={() => runAction("Control import completed", async () => {
              const result = await apiPost<{ id: string; message: string; summary: { created: Array<{ title: string }> } }>("/imports/controls", personaId);
              setImportSummary(`${result.message}: ${result.summary.created.map((item) => item.title).join(", ") || "no records created"}`);
            })}
            exportReport={() => runAction("Export completed and logged", async () => {
              const result = await apiPost<{ id: string; recordCount: number; message: string }>("/exports/executive-report", personaId);
              setExportSummary(`${result.message}: ${result.recordCount} records`);
            })}
          />
        )}
            </>
          )} />
        </Routes>
      </main>
    </div>
  );
}

function CommandCenter({
  state,
  setActiveView,
  setPersonaId,
  submitRCSA,
  failAudit
}: {
  state: LoadState;
  setActiveView: (view: ViewKey) => void;
  setPersonaId: (id: string) => void;
  submitRCSA: () => void;
  failAudit: () => void;
}) {
  const findingCount = state.findings.filter((item) => item.status !== "Closed").length;
  const issueCount = state.issues.filter((item) => item.status !== "Closed").length;
  return (
    <div className="content-page">
      <section className="dashboard-grid">
        {(state.dashboard?.kpis ?? []).map((kpi) => (
          <button key={kpi.label} type="button" className={`kpi-card ${kpi.tone}`} onClick={() => setActiveView(kpi.label.includes("Risk") ? "controls" : "issues")}>
            <span>{kpi.label}</span>
            <strong>{kpi.value}</strong>
          </button>
        ))}
      </section>

      <section className="journey-grid">
        <JourneyCard title="RCSA changes risk posture" status={state.rcsa[0]?.status ?? "Assigned"} body="Submit the control assessment and watch control effectiveness, residual risk, obligation coverage, tasks and ledger records change." action="Run RCSA" onClick={() => {
          setPersonaId("usr-owner");
          submitRCSA();
        }} />
        <JourneyCard title="Audit failure creates remediation" status={findingCount ? `${findingCount} finding` : "Ready"} body="Fail the audit test to generate a finding, issue, action plan, relationships, task and events from the same command." action="Run Audit Test" onClick={() => {
          setPersonaId("usr-auditor-a");
          failAudit();
        }} danger />
        <JourneyCard title="Evidence moves across teams" status={`${state.evidence.length} items`} body="Reuse evidence from the control workspace into the audit test and verify the access event in the ledger." action="Open Evidence" onClick={() => setActiveView("evidence")} />
        <JourneyCard title="Issues drive action ownership" status={`${issueCount} open`} body="Close the audit issue and complete the linked action plan from the remediation workspace." action="Open Issues" onClick={() => setActiveView("issues")} />
      </section>

      <section className="workspace-grid">
        <Panel title="Top Risks" icon={<AlertTriangle size={19} />}>
          <div className="table-list">
            {state.risks.slice(0, 5).map((risk) => (
              <Row key={risk.id} title={risk.title} meta={`${risk.category} · ${risk.region}`} status={risk.exposure} score={risk.residualScore} />
            ))}
          </div>
        </Panel>
        <Panel title="Control Health" icon={<ShieldCheck size={19} />}>
          <div className="table-list">
            {state.controls.slice(0, 5).map((control) => (
              <div key={control.id} className="table-row">
                <div>
                  <strong>{control.title}</strong>
                  <small>{control.ownerName} · {control.frequency}</small>
                </div>
                <span className="score">{control.relationshipCount}</span>
                <StatusBadge value={control.effectiveness} />
              </div>
            ))}
          </div>
        </Panel>
      </section>
    </div>
  );
}

function TasksView({
  tasks,
  rcsa,
  busy,
  completeTask,
  submitRCSA
}: {
  tasks: Task[];
  rcsa: RCSA[];
  busy: boolean;
  completeTask: (task: Task) => void;
  submitRCSA: (item: RCSA) => void;
}) {
  return (
    <div className="content-page split-layout">
      <Panel title="Task Inbox" icon={<Workflow size={19} />}>
        <div className="record-list">
          {tasks.map((task) => (
            <article key={task.id} className="record-card">
              <div className="record-main">
                <div>
                  <strong>{task.title}</strong>
                  <p>{task.description}</p>
                  <small>{task.objectType} · {task.priority} · due {task.dueAt}</small>
                </div>
                <StatusBadge value={task.status} />
              </div>
              <div className="record-actions">
                <button className="secondary-button" disabled={busy || task.status === "Completed"} onClick={() => completeTask(task)}>
                  <CheckCircle2 size={16} />
                  Complete Task
                </button>
              </div>
            </article>
          ))}
        </div>
      </Panel>

      <Panel title="RCSA Assessments" icon={<ClipboardCheck size={19} />}>
        <div className="record-list">
          {rcsa.map((item) => (
            <article key={item.id} className="record-card">
              <div className="record-main">
                <div>
                  <strong>{item.control}</strong>
                  <p>{item.assignee}</p>
                  <small>Due {item.dueAt}</small>
                </div>
                <StatusBadge value={`${item.status} · ${item.rating}`} />
              </div>
              <button className="primary-button" data-testid="task-submit-rcsa" disabled={busy} onClick={() => submitRCSA(item)}>
                <ClipboardCheck size={16} />
                Submit Assessment
              </button>
            </article>
          ))}
        </div>
      </Panel>
    </div>
  );
}

function RisksControlsView({
  risks,
  controls,
  impact,
  objectSummary,
  objectTimeline,
  selectedRisk,
  selectedControl,
  setSelectedRiskId,
  setSelectedControlId,
  formTitle,
  setFormTitle,
  formDescription,
  setFormDescription,
  busy,
  createRisk,
  createControl,
  updateRisk,
  updateControl
}: {
  risks: Risk[];
  controls: Control[];
  impact: ControlImpact | null;
  objectSummary: ObjectSummary | null;
  objectTimeline: EventRecord[];
  selectedRisk?: Risk;
  selectedControl?: Control;
  setSelectedRiskId: (id: string) => void;
  setSelectedControlId: (id: string) => void;
  formTitle: string;
  setFormTitle: (value: string) => void;
  formDescription: string;
  setFormDescription: (value: string) => void;
  busy: boolean;
  createRisk: () => void;
  createControl: () => void;
  updateRisk: () => void;
  updateControl: () => void;
}) {
  const navigate = useNavigate();
  return (
    <div className="content-page">
      <section className="workspace-grid wide-left">
        <Panel title="Risk Register" icon={<AlertTriangle size={19} />}>
          <div className="record-list compact-scroll">
            {risks.map((risk) => (
              <button key={risk.id} type="button" className={`record-card selectable ${selectedRisk?.id === risk.id ? "selected" : ""}`} onClick={() => setSelectedRiskId(risk.id)}>
                <div className="record-main">
                  <div>
                    <strong>{risk.title}</strong>
                    <small>{risk.category} · {risk.ownerName}</small>
                  </div>
                  <StatusBadge value={risk.exposure} />
                </div>
                <span className="score">{risk.residualScore}</span>
              </button>
            ))}
          </div>
        </Panel>

        <Panel title="Controls" icon={<ShieldCheck size={19} />}>
          <div className="record-list compact-scroll">
            {controls.map((control) => (
              <button key={control.id} type="button" className={`record-card selectable ${selectedControl?.id === control.id ? "selected" : ""}`} onClick={() => setSelectedControlId(control.id)}>
                <div className="record-main">
                  <div>
                    <strong>{control.title}</strong>
                    <small>{control.ownerName} · {control.automation}</small>
                  </div>
                  <StatusBadge value={control.effectiveness} />
                </div>
              </button>
            ))}
          </div>
        </Panel>
      </section>

      <section className="object-layout">
        <div className="object-main">
          <Panel title="Control Detail" icon={<ShieldCheck size={19} />}>
            {selectedControl && (
              <div className="control-detail" data-testid="control-detail">
                <div className="detail-heading">
                  <div>
                    <p className="eyebrow">Platform control object</p>
                    <h2>{selectedControl.title}</h2>
                  </div>
                  <StatusBadge value={selectedControl.effectiveness} />
                </div>
                <p>{selectedControl.description}</p>
                <div className="metadata-grid">
                  <Meta icon={<UserRound size={16} />} label="Owner" value={selectedControl.ownerName} />
                  <Meta icon={<Landmark size={16} />} label="Business unit" value={selectedControl.businessUnit} />
                  <Meta icon={<Gauge size={16} />} label="Frequency" value={selectedControl.frequency} />
                  <Meta icon={<Fingerprint size={16} />} label="Automation" value={selectedControl.automation} />
                </div>
                {objectSummary && (
                  <div className="metadata-grid">
                    <Meta icon={<GitBranch size={16} />} label="Relationships" value={String(objectSummary.relationshipCount)} />
                    <Meta icon={<Activity size={16} />} label="Timeline events" value={String(objectSummary.eventCount)} />
                    <Meta icon={<Workflow size={16} />} label="Open tasks" value={String(objectSummary.openTaskCount)} />
                    <Meta icon={<Database size={16} />} label="Object ID" value={objectSummary.id} />
                  </div>
                )}
                <div className="record-actions">
                  <button className="primary-button" type="button" disabled={busy} onClick={() => navigate(`/controls/${selectedControl.id}`)}>
                    <ArrowRight size={16} />
                    Open Full Detail
                  </button>
                  <button className="secondary-button" disabled={busy} onClick={updateControl}>
                    <CheckCircle2 size={16} />
                    Mark Mostly Effective
                  </button>
                </div>
              </div>
            )}
          </Panel>

          <Panel title="Impact Analysis" icon={<GitBranch size={19} />}>
            <div className="impact-grid" data-testid="impact-panel">
              <ImpactColumn title="Risks" items={(impact?.risks ?? []).map((item) => [item.title, item.exposure, item.residualScore.toString()])} />
              <ImpactColumn title="Obligations" items={(impact?.obligations ?? []).map((item) => [item.title, item.coverage, item.domain])} />
              <ImpactColumn title="Findings" items={(impact?.findings ?? []).map((item) => [item.title, item.severity, item.status])} />
              <ImpactColumn title="Issues" items={(impact?.issues ?? []).map((item) => [item.title, item.severity, item.status])} />
            </div>
          </Panel>

          <Panel title="Object Timeline" icon={<Activity size={19} />}>
            <div className="event-list" data-testid="object-timeline">
              {objectTimeline.length === 0 ? <EmptyState text="No events yet for the selected control." /> : null}
              {objectTimeline.map((event) => (
                <div key={event.id} className="event-row">
                  <span>{event.eventType}</span>
                  <strong>{event.aggregateType}</strong>
                  <small>{event.actor} · {new Date(event.occurredAt).toLocaleString()}</small>
                </div>
              ))}
            </div>
          </Panel>
        </div>

        <aside className="object-side">
          <Panel title="Create Or Update Records" icon={<PlusCircle size={19} />}>
            <ObjectComposer formTitle={formTitle} setFormTitle={setFormTitle} formDescription={formDescription} setFormDescription={setFormDescription} />
            <div className="button-grid two">
              <button className="primary-button" data-testid="create-risk" disabled={busy} onClick={createRisk}>
                <PlusCircle size={16} />
                Create Risk
              </button>
              <button className="primary-button" data-testid="create-control" disabled={busy} onClick={createControl}>
                <PlusCircle size={16} />
                Create Control
              </button>
              <button className="secondary-button" disabled={busy || !selectedRisk} onClick={updateRisk}>
                <CheckCircle2 size={16} />
                Monitor Risk
              </button>
              <button className="secondary-button" disabled={busy || !selectedRisk} onClick={() => selectedRisk && navigate(`/risks/${selectedRisk.id}`)}>
                <ArrowRight size={16} />
                Open Risk
              </button>
              <button className="secondary-button" disabled={busy || !selectedControl} onClick={updateControl}>
                <CheckCircle2 size={16} />
                Update Control
              </button>
            </div>
          </Panel>
        </aside>
      </section>
    </div>
  );
}

function ComplianceView({
  obligations,
  relationships,
  selectedObligation,
  setSelectedObligationId,
  selectedControl,
  formTitle,
  setFormTitle,
  formDescription,
  setFormDescription,
  pendingRelationship,
  busy,
  createObligation,
  createGap,
  createMapping,
  approveMapping
}: {
  obligations: Obligation[];
  relationships: Relationship[];
  selectedObligation?: Obligation;
  setSelectedObligationId: (id: string) => void;
  selectedControl?: Control;
  formTitle: string;
  setFormTitle: (value: string) => void;
  formDescription: string;
  setFormDescription: (value: string) => void;
  pendingRelationship?: Relationship;
  busy: boolean;
  createObligation: () => void;
  createGap: () => void;
  createMapping: () => void;
  approveMapping: () => void;
}) {
  return (
    <div className="content-page workspace-grid wide-left">
      <Panel title="Obligation Catalog" icon={<Landmark size={19} />}>
        <div className="record-list compact-scroll">
          {obligations.map((obligation) => (
            <button key={obligation.id} type="button" className={`record-card selectable ${selectedObligation?.id === obligation.id ? "selected" : ""}`} onClick={() => setSelectedObligationId(obligation.id)}>
              <div className="record-main">
                <div>
                  <strong>{obligation.title}</strong>
                  <p>{obligation.requirement}</p>
                  <small>{obligation.source} · {obligation.jurisdiction}</small>
                </div>
                <StatusBadge value={obligation.coverage} />
              </div>
            </button>
          ))}
        </div>
      </Panel>

      <div className="stacked-panels">
        <Panel title="Coverage Actions" icon={<ListChecks size={19} />}>
          <ObjectComposer formTitle={formTitle} setFormTitle={setFormTitle} formDescription={formDescription} setFormDescription={setFormDescription} />
          <div className="button-grid two">
            <button className="primary-button" disabled={busy} onClick={createObligation}>
              <PlusCircle size={16} />
              Create Obligation
            </button>
            <button className="danger-button" disabled={busy || !selectedObligation} onClick={createGap}>
              <AlertTriangle size={16} />
              Create Gap
            </button>
            <button className="secondary-button" data-testid="create-mapping" disabled={busy || !selectedControl || !selectedObligation} onClick={createMapping}>
              <GitBranch size={16} />
              Create Mapping
            </button>
            <button className="secondary-button" data-testid="approve-mapping" disabled={busy || !pendingRelationship} onClick={approveMapping}>
              <CheckCircle2 size={16} />
              Approve Mapping
            </button>
          </div>
        </Panel>

        <Panel title="Active Mappings" icon={<GitBranch size={19} />}>
          <div className="relationship-list">
            {relationships.slice(0, 8).map((rel) => (
              <RelationshipRow key={rel.id} relationship={rel} />
            ))}
          </div>
        </Panel>
      </div>
    </div>
  );
}

function EvidenceView({
  evidence,
  selectedEvidence,
  setSelectedEvidenceId,
  formTitle,
  setFormTitle,
  formDescription,
  setFormDescription,
  busy,
  createEvidence,
  issueUploadURL,
  issueDownloadURL,
  reuseEvidence
}: {
  evidence: Evidence[];
  selectedEvidence?: Evidence;
  setSelectedEvidenceId: (id: string) => void;
  formTitle: string;
  setFormTitle: (value: string) => void;
  formDescription: string;
  setFormDescription: (value: string) => void;
  busy: boolean;
  createEvidence: () => void;
  issueUploadURL: () => void;
  issueDownloadURL: () => void;
  reuseEvidence: () => void;
}) {
  return (
    <div className="content-page object-layout">
      <Panel title="Evidence Records" icon={<UploadCloud size={19} />}>
        <div className="record-list compact-scroll">
          {evidence.map((item) => (
            <button key={item.id} type="button" className={`record-card selectable ${selectedEvidence?.id === item.id ? "selected" : ""}`} onClick={() => setSelectedEvidenceId(item.id)}>
              <div className="record-main">
                <div>
                  <strong>{item.title}</strong>
                  <p>{item.description}</p>
                  <small>{item.fileName} · {item.version}</small>
                </div>
                <StatusBadge value={item.sensitivity} />
              </div>
            </button>
          ))}
        </div>
      </Panel>

      <aside className="object-side">
        <Panel title="Evidence Detail" icon={<FilePlus2 size={19} />}>
          {selectedEvidence && (
            <div className="control-detail">
              <div className="detail-heading">
                <h2>{selectedEvidence.title}</h2>
                <StatusBadge value={selectedEvidence.status} />
              </div>
              <p>{selectedEvidence.description}</p>
              <div className="metadata-grid two">
                <Meta icon={<UploadCloud size={16} />} label="File" value={selectedEvidence.fileName} />
                <Meta icon={<Lock size={16} />} label="Sensitivity" value={selectedEvidence.sensitivity} />
                <Meta icon={<Landmark size={16} />} label="Business unit" value={selectedEvidence.businessUnit} />
                <Meta icon={<Fingerprint size={16} />} label="Checksum" value={selectedEvidence.checksum} />
              </div>
              <button className="primary-button" data-testid="reuse-evidence" disabled={busy} onClick={reuseEvidence}>
                <Link2 size={16} />
                Reuse For Audit Test
              </button>
              <div className="button-grid two">
                <button className="secondary-button" data-testid="upload-url" disabled={busy} onClick={issueUploadURL}>
                  <UploadCloud size={16} />
                  Upload URL
                </button>
                <button className="secondary-button" data-testid="download-url" disabled={busy} onClick={issueDownloadURL}>
                  <Download size={16} />
                  Download URL
                </button>
              </div>
            </div>
          )}
        </Panel>

        <Panel title="Create Evidence Metadata" icon={<PlusCircle size={19} />}>
          <ObjectComposer formTitle={formTitle} setFormTitle={setFormTitle} formDescription={formDescription} setFormDescription={setFormDescription} />
          <button className="primary-button" disabled={busy} onClick={createEvidence}>
            <PlusCircle size={16} />
            Create Evidence
          </button>
        </Panel>
      </aside>
    </div>
  );
}

function AuditView({
  engagements,
  auditTests,
  selectedAuditTest,
  setSelectedAuditTestId,
  selectedControl,
  formTitle,
  setFormTitle,
  formDescription,
  setFormDescription,
  busy,
  createEngagement,
  createAuditTest,
  failAudit
}: {
  engagements: AuditEngagement[];
  auditTests: AuditTest[];
  selectedAuditTest?: AuditTest;
  setSelectedAuditTestId: (id: string) => void;
  selectedControl?: Control;
  formTitle: string;
  setFormTitle: (value: string) => void;
  formDescription: string;
  setFormDescription: (value: string) => void;
  busy: boolean;
  createEngagement: () => void;
  createAuditTest: () => void;
  failAudit: () => void;
}) {
  return (
    <div className="content-page workspace-grid wide-left">
      <Panel title="Audit Tests" icon={<FileSearch size={19} />}>
        <div className="record-list compact-scroll">
          {auditTests.map((test) => (
            <button key={test.id} type="button" className={`record-card selectable ${selectedAuditTest?.id === test.id ? "selected" : ""}`} onClick={() => setSelectedAuditTestId(test.id)}>
              <div className="record-main">
                <div>
                  <strong>{test.title}</strong>
                  <p>{test.procedure}</p>
                  <small>{test.control} · {test.requestedEvidence}</small>
                </div>
                <StatusBadge value={test.status} />
              </div>
              <div className="result-line">
                <strong>{test.result}</strong>
                <span>{test.conclusion}</span>
              </div>
            </button>
          ))}
        </div>
      </Panel>

      <div className="stacked-panels">
        <Panel title="Engagements" icon={<ClipboardCheck size={19} />}>
          <div className="compact-list">
            {engagements.map((engagement) => (
              <div key={engagement.id} className="compact-row">
                <span>{engagement.status}</span>
                <strong>{engagement.title}</strong>
                <small>{engagement.region}</small>
              </div>
            ))}
          </div>
        </Panel>

        <Panel title="Audit Commands" icon={<Siren size={19} />}>
          <ObjectComposer formTitle={formTitle} setFormTitle={setFormTitle} formDescription={formDescription} setFormDescription={setFormDescription} />
          <div className="button-grid two">
            <button className="primary-button" disabled={busy} onClick={createEngagement}>
              <PlusCircle size={16} />
              Create Engagement
            </button>
            <button className="primary-button" disabled={busy || !selectedControl} onClick={createAuditTest}>
              <PlusCircle size={16} />
              Create Test
            </button>
            <button className="danger-button" data-testid="audit-view-fail-test" disabled={busy || !selectedAuditTest} onClick={failAudit}>
              <Siren size={16} />
              Fail Selected Test
            </button>
          </div>
        </Panel>
      </div>
    </div>
  );
}

function IssuesView({
  findings,
  issues,
  actions,
  selectedIssue,
  selectedAction,
  setSelectedIssueId,
  setSelectedActionId,
  busy,
  closeIssue,
  completeAction,
  completeTask
}: {
  findings: Finding[];
  issues: Issue[];
  actions: ActionPlan[];
  selectedIssue?: Issue;
  selectedAction?: ActionPlan;
  setSelectedIssueId: (id: string) => void;
  setSelectedActionId: (id: string) => void;
  busy: boolean;
  closeIssue: () => void;
  completeAction: () => void;
  completeTask: () => void;
}) {
  return (
    <div className="content-page">
      <section className="workspace-grid">
        <Panel title="Findings" icon={<AlertTriangle size={19} />}>
          <div className="record-list">
            {findings.length === 0 ? <EmptyState text="No visible findings for this persona." /> : null}
            {findings.map((finding) => (
              <article key={finding.id} className="record-card">
                <div className="record-main">
                  <div>
                    <strong>{finding.title}</strong>
                    <p>{finding.description}</p>
                    <small>{finding.control} · {finding.region}</small>
                  </div>
                  <StatusBadge value={`${finding.severity} · ${finding.status}`} />
                </div>
              </article>
            ))}
          </div>
        </Panel>

        <Panel title="Issues" icon={<Siren size={19} />}>
          <div className="record-list">
            {issues.length === 0 ? <EmptyState text="No issues yet. Fail the audit test to create one." /> : null}
            {issues.map((issue) => (
              <button key={issue.id} type="button" className={`record-card selectable ${selectedIssue?.id === issue.id ? "selected" : ""}`} onClick={() => setSelectedIssueId(issue.id)}>
                <div className="record-main">
                  <div>
                    <strong>{issue.title}</strong>
                    <p>{issue.description}</p>
                    <small>{issue.owner} · due {issue.dueAt}</small>
                  </div>
                  <StatusBadge value={`${issue.severity} · ${issue.status}`} />
                </div>
              </button>
            ))}
            <button className="primary-button" disabled={busy || !selectedIssue} onClick={closeIssue}>
              <CheckCircle2 size={16} />
              Close Selected Issue
            </button>
          </div>
        </Panel>
      </section>

      <Panel title="Action Plans" icon={<ListChecks size={19} />}>
        <div className="record-list">
          {actions.length === 0 ? <EmptyState text="No action plans yet. Audit failures create action ownership here." /> : null}
          {actions.map((action) => (
            <button key={action.id} type="button" className={`record-card selectable ${selectedAction?.id === action.id ? "selected" : ""}`} onClick={() => setSelectedActionId(action.id)}>
              <div className="record-main">
                <div>
                  <strong>{action.title}</strong>
                  <p>{action.description}</p>
                  <small>{action.owner} · due {action.dueAt}</small>
                </div>
                <StatusBadge value={action.status} />
              </div>
            </button>
          ))}
          <div className="record-actions">
            <button className="secondary-button" disabled={busy || !selectedAction} onClick={completeAction}>
              <CheckCircle2 size={16} />
              Complete Action Plan
            </button>
            <button className="secondary-button" disabled={busy} onClick={completeTask}>
              <ClipboardCheck size={16} />
              Complete Open Task
            </button>
          </div>
        </div>
      </Panel>
    </div>
  );
}

function RelationshipsView({
  relationships,
  impact,
  pendingRelationship,
  busy,
  approveMapping
}: {
  relationships: Relationship[];
  impact: ControlImpact | null;
  pendingRelationship?: Relationship;
  busy: boolean;
  approveMapping: () => void;
}) {
  return (
    <div className="content-page workspace-grid wide-left">
      <Panel title="Relationship Records" icon={<GitBranch size={19} />}>
        <div className="relationship-list">
          {relationships.map((relationship) => (
            <RelationshipRow key={relationship.id} relationship={relationship} />
          ))}
        </div>
      </Panel>
      <Panel title="Selected Control Traversal" icon={<Activity size={19} />}>
        <div className="impact-grid two">
          <ImpactColumn title="Risks" items={(impact?.risks ?? []).map((item) => [item.title, item.exposure, item.residualScore.toString()])} />
          <ImpactColumn title="Obligations" items={(impact?.obligations ?? []).map((item) => [item.title, item.coverage, item.domain])} />
          <ImpactColumn title="Findings" items={(impact?.findings ?? []).map((item) => [item.title, item.severity, item.status])} />
          <ImpactColumn title="Issues" items={(impact?.issues ?? []).map((item) => [item.title, item.severity, item.status])} />
        </div>
        <button className="primary-button" disabled={busy || !pendingRelationship} onClick={approveMapping}>
          <CheckCircle2 size={16} />
          Approve Pending Relationship
        </button>
      </Panel>
    </div>
  );
}

function EventsView({
  events,
  policyDecisions,
  searchQuery,
  setSearchQuery,
  searchResults,
  runSearch,
  abacProbe,
  busy
}: {
  events: EventRecord[];
  policyDecisions: PolicyDecision[];
  searchQuery: string;
  setSearchQuery: (value: string) => void;
  searchResults: Array<Record<string, string>>;
  runSearch: () => void;
  abacProbe: () => void;
  busy: boolean;
}) {
  return (
    <div className="content-page">
      <section className="workspace-grid">
        <Panel title="Global Search" icon={<Search size={19} />}>
          <div className="search-row">
            <input
              aria-label="Search"
              value={searchQuery}
              onChange={(event) => setSearchQuery(event.target.value)}
              onKeyDown={(event) => {
                if (event.key === "Enter") {
                  runSearch();
                }
              }}
            />
            <button className="icon-button" aria-label="Run search" onClick={runSearch}>
              <Search size={18} />
            </button>
          </div>
          <div className="compact-list">
            {searchResults.slice(0, 8).map((result) => (
              <div key={`${result.objectType}-${result.id}`} className="compact-row">
                <span>{result.objectType}</span>
                <strong>{result.title}</strong>
                <StatusBadge value={result.status} />
              </div>
            ))}
          </div>
        </Panel>

        <Panel title="ABAC Probe" icon={<Lock size={19} />}>
          <div className="probe-box">
            <Lock size={34} />
            <div>
              <strong>Region restricted finding</strong>
              <p>Run with Auditor Region A to create a denial policy decision and access event.</p>
            </div>
          </div>
          <button className="danger-button" data-testid="abac-probe" disabled={busy} onClick={abacProbe}>
            <Lock size={16} />
            Open Region B Finding
          </button>
        </Panel>
      </section>

      <section className="workspace-grid wide-left">
        <Panel title="Event Ledger And Outbox" icon={<Database size={19} />}>
          <div className="event-list" data-testid="event-ledger">
            {events.map((event) => (
              <div key={event.id} className="event-row">
                <span>{event.eventType}</span>
                <strong>{event.aggregateType}</strong>
                <small>{event.actor} · {new Date(event.occurredAt).toLocaleString()}</small>
              </div>
            ))}
          </div>
        </Panel>

        <Panel title="Policy Decisions" icon={<Fingerprint size={19} />}>
          <div className="event-list">
            {policyDecisions.map((decision) => (
              <div key={decision.id} className={`decision-row ${decision.decision}`}>
                <span>{decision.decision}</span>
                <strong>{decision.action} · {decision.objectType}</strong>
                <small>{decision.actor} · {decision.reason}</small>
              </div>
            ))}
          </div>
        </Panel>
      </section>
    </div>
  );
}

function DataOpsView({
  importSummary,
  exportSummary,
  busy,
  resetDemo,
  importControls,
  exportReport
}: {
  importSummary: string | null;
  exportSummary: string | null;
  busy: boolean;
  resetDemo: () => void;
  importControls: () => void;
  exportReport: () => void;
}) {
  return (
    <div className="content-page workspace-grid">
      <Panel title="Import Workbench" icon={<Database size={19} />}>
        <div className="data-card">
          <UploadCloud size={36} />
          <div>
            <strong>Controls import</strong>
            <p>Creates the vendor bank account change review control and logs the import summary.</p>
          </div>
        </div>
        <button className="primary-button" data-testid="import-controls" disabled={busy} onClick={importControls}>
          <Database size={16} />
          Import Controls
        </button>
        {importSummary && <p className="muted">{importSummary}</p>}
      </Panel>

      <Panel title="Export And Demo Controls" icon={<Download size={19} />}>
        <div className="data-card">
          <Download size={36} />
          <div>
            <strong>Executive report export</strong>
            <p>Packages risks, controls and obligations into an evented export record.</p>
          </div>
        </div>
        <div className="button-grid two">
          <button className="primary-button" data-testid="export-report" disabled={busy} onClick={exportReport}>
            <Download size={16} />
            Export Report
          </button>
          <button className="secondary-button" disabled={busy} onClick={resetDemo}>
            <RefreshCw size={16} />
            Reset Dataset
          </button>
        </div>
        {exportSummary && <p className="muted">{exportSummary}</p>}
      </Panel>
    </div>
  );
}

function JourneyCard({ title, status, body, action, onClick, danger }: { title: string; status: string; body: string; action: string; onClick: () => void; danger?: boolean }) {
  return (
    <article className="journey-card">
      <div className="detail-heading">
        <h2>{title}</h2>
        <StatusBadge value={status} />
      </div>
      <p>{body}</p>
      <button className={danger ? "danger-button" : "primary-button"} onClick={onClick}>
        {danger ? <Siren size={16} /> : <ArrowRight size={16} />}
        {action}
      </button>
    </article>
  );
}

function Panel({ title, icon, children }: { title: string; icon: ReactNode; children: ReactNode }) {
  return (
    <section className="panel">
      <header className="panel-header">
        <div className="panel-title">
          {icon}
          <h2>{title}</h2>
        </div>
      </header>
      {children}
    </section>
  );
}

function ObjectComposer({
  formTitle,
  setFormTitle,
  formDescription,
  setFormDescription
}: {
  formTitle: string;
  setFormTitle: (value: string) => void;
  formDescription: string;
  setFormDescription: (value: string) => void;
}) {
  return (
    <div className="form-grid">
      <label className="field-label" htmlFor="object-title">Object title</label>
      <input id="object-title" value={formTitle} onChange={(event) => setFormTitle(event.target.value)} />
      <label className="field-label" htmlFor="object-description">Description</label>
      <textarea id="object-description" value={formDescription} onChange={(event) => setFormDescription(event.target.value)} />
    </div>
  );
}

function StatusBadge({ value }: { value: string }) {
  const tone = /deny|failed|ineffective|above|risk|gap|open|high|restricted/i.test(value)
    ? "danger"
    : /partial|mostly|ready|recommended|assigned|remediation|pending|draft/i.test(value)
      ? "warning"
      : "ok";
  return <span className={`status ${tone}`}>{value}</span>;
}

function Meta({ icon, label, value }: { icon: ReactNode; label: string; value: string }) {
  return (
    <div className="meta">
      {icon}
      <span>{label}</span>
      <strong>{value}</strong>
    </div>
  );
}

function ImpactColumn({ title, items }: { title: string; items: string[][] }) {
  return (
    <div className="impact-column">
      <h3>{title}</h3>
      {items.length === 0 ? (
        <p className="muted">No linked records yet</p>
      ) : (
        items.map(([primary, secondary, tertiary], index) => (
          <div key={`${title}-${primary}-${index}`} className="impact-item">
            <strong>{primary}</strong>
            <span>{secondary}</span>
            <small>{tertiary}</small>
          </div>
        ))
      )}
    </div>
  );
}

function Row({ title, meta, status, score }: { title: string; meta: string; status: string; score: number }) {
  return (
    <div className="table-row">
      <div>
        <strong>{title}</strong>
        <small>{meta}</small>
      </div>
      <div className="score">{score}</div>
      <StatusBadge value={status} />
    </div>
  );
}

function RelationshipRow({ relationship }: { relationship: Relationship }) {
  return (
    <div className="relationship-row">
      <span>{relationship.sourceTitle}</span>
      <ArrowRight size={14} />
      <strong>{relationship.relationshipType}</strong>
      <ArrowRight size={14} />
      <span>{relationship.targetTitle}</span>
      <StatusBadge value={relationship.status} />
    </div>
  );
}

function EmptyState({ text }: { text: string }) {
  return <div className="empty-state">{text}</div>;
}
