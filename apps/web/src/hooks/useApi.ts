import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  apiGet,
  apiPost,
  apiPatch,
  type Control,
  type Risk,
  type Dashboard,
  type Task,
  type Evidence,
  type Relationship,
  type Obligation,
  type AuditTest,
  type AuditEngagement,
  type Finding,
  type Issue,
  type ActionPlan,
  type EventRecord,
  type RCSA,
  type PolicyDecision,
  type ObjectSummary,
  type EvidenceURL
} from "../api";

// Dashboard
export function useDashboard(personaId: string) {
  return useQuery({
    queryKey: ["dashboard", personaId],
    queryFn: () => apiGet<Dashboard>("/dashboard/executive", personaId)
  });
}

// Controls
export function useControls(personaId: string) {
  return useQuery({
    queryKey: ["controls", personaId],
    queryFn: () => apiGet<Control[]>("/controls", personaId)
  });
}

export function useControl(personaId: string, id: string) {
  return useQuery({
    queryKey: ["control", personaId, id],
    queryFn: () => apiGet<Control>(`/controls/${id}`, personaId),
    enabled: !!id
  });
}

export function useControlImpact(personaId: string, id: string) {
  return useQuery({
    queryKey: ["control-impact", personaId, id],
    queryFn: () => apiGet<{ control: Control; risks: Risk[]; obligations: any[]; findings: any[]; issues: any[] }>(`/controls/${id}/impact`, personaId),
    enabled: !!id
  });
}

export function useObjectSummary(personaId: string, type: string, id: string) {
  return useQuery({
    queryKey: ["object-summary", personaId, type, id],
    queryFn: () => apiGet<ObjectSummary>(`/objects/${type}/${id}/summary`, personaId),
    enabled: !!id
  });
}

export function useObjectTimeline(personaId: string, type: string, id: string) {
  return useQuery({
    queryKey: ["object-timeline", personaId, type, id],
    queryFn: () => apiGet<EventRecord[]>(`/objects/${type}/${id}/timeline`, personaId),
    enabled: !!id
  });
}

// Risks
export function useRisks(personaId: string) {
  return useQuery({
    queryKey: ["risks", personaId],
    queryFn: () => apiGet<Risk[]>("/risks", personaId)
  });
}

export function useRisk(personaId: string, id: string) {
  return useQuery({
    queryKey: ["risk", personaId, id],
    queryFn: () => apiGet<Risk>(`/risks/${id}`, personaId),
    enabled: !!id
  });
}

// Obligations
export function useObligations(personaId: string) {
  return useQuery({
    queryKey: ["obligations", personaId],
    queryFn: () => apiGet<Obligation[]>("/obligations", personaId)
  });
}

export function useObligation(personaId: string, id: string) {
  return useQuery({
    queryKey: ["obligation", personaId, id],
    queryFn: () => apiGet<Obligation>(`/obligations/${id}`, personaId),
    enabled: !!id
  });
}

// Tasks
export function useTasks(personaId: string) {
  return useQuery({
    queryKey: ["tasks", personaId],
    queryFn: () => apiGet<Task[]>("/tasks", personaId)
  });
}

// Evidence
export function useEvidence(personaId: string) {
  return useQuery({
    queryKey: ["evidence", personaId],
    queryFn: () => apiGet<Evidence[]>("/evidence", personaId)
  });
}

export function useEvidenceItem(personaId: string, id: string) {
  return useQuery({
    queryKey: ["evidence-item", personaId, id],
    queryFn: () => apiGet<Evidence>(`/evidence/${id}`, personaId),
    enabled: !!id
  });
}

// Relationships
export function useRelationships(personaId: string) {
  return useQuery({
    queryKey: ["relationships", personaId],
    queryFn: () => apiGet<Relationship[]>("/relationships", personaId)
  });
}

// Audit
export function useAuditTests(personaId: string) {
  return useQuery({
    queryKey: ["audit-tests", personaId],
    queryFn: () => apiGet<AuditTest[]>("/audit-tests", personaId)
  });
}

export function useAuditTest(personaId: string, id: string) {
  return useQuery({
    queryKey: ["audit-test", personaId, id],
    queryFn: () => apiGet<AuditTest>(`/audit-tests/${id}`, personaId),
    enabled: !!id
  });
}

export function useAuditEngagements(personaId: string) {
  return useQuery({
    queryKey: ["audit-engagements", personaId],
    queryFn: () => apiGet<AuditEngagement[]>("/audit-engagements", personaId)
  });
}

// Issues
export function useIssues(personaId: string) {
  return useQuery({
    queryKey: ["issues", personaId],
    queryFn: () => apiGet<Issue[]>("/issues", personaId)
  });
}

export function useIssue(personaId: string, id: string) {
  return useQuery({
    queryKey: ["issue", personaId, id],
    queryFn: () => apiGet<Issue>(`/issues/${id}`, personaId),
    enabled: !!id
  });
}

export function useFindings(personaId: string) {
  return useQuery({
    queryKey: ["findings", personaId],
    queryFn: () => apiGet<Finding[]>("/findings", personaId)
  });
}

export function useFinding(personaId: string, id: string) {
  return useQuery({
    queryKey: ["finding", personaId, id],
    queryFn: () => apiGet<Finding>(`/findings/${id}`, personaId),
    enabled: !!id
  });
}

export function useActionPlans(personaId: string) {
  return useQuery({
    queryKey: ["action-plans", personaId],
    queryFn: () => apiGet<ActionPlan[]>("/action-plans", personaId)
  });
}

// Events
export function useEvents(personaId: string) {
  return useQuery({
    queryKey: ["events", personaId],
    queryFn: () => apiGet<EventRecord[]>("/events", personaId)
  });
}

export function usePolicyDecisions(personaId: string) {
  return useQuery({
    queryKey: ["policy-decisions", personaId],
    queryFn: () => apiGet<PolicyDecision[]>("/policy-decisions", personaId)
  });
}

// RCSA
export function useRCSA(personaId: string) {
  return useQuery({
    queryKey: ["rcsa", personaId],
    queryFn: () => apiGet<RCSA[]>("/rcsa", personaId)
  });
}

// Mutations
export function useCreateRisk(personaId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: any) => apiPost("/risks", personaId, body),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["risks", personaId] })
  });
}

export function useUpdateRisk(personaId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: any }) => apiPatch(`/risks/${id}`, personaId, body),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["risks", personaId] });
      qc.invalidateQueries({ queryKey: ["dashboard", personaId] });
    }
  });
}

export function useCreateControl(personaId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: any) => apiPost("/controls", personaId, body),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["controls", personaId] })
  });
}

export function useUpdateControl(personaId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: any }) => apiPatch(`/controls/${id}`, personaId, body),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["controls", personaId] });
      qc.invalidateQueries({ queryKey: ["dashboard", personaId] });
    }
  });
}

export function useCompleteTask(personaId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => apiPost(`/tasks/${id}/complete`, personaId),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["tasks", personaId] })
  });
}

export function useIssueEvidenceUploadURL(personaId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => apiPost<EvidenceURL>(`/evidence/${id}/upload-url`, personaId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["evidence", personaId] });
      qc.invalidateQueries({ queryKey: ["events", personaId] });
    }
  });
}

export function useIssueEvidenceDownloadURL(personaId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => apiPost<EvidenceURL>(`/evidence/${id}/download-url`, personaId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["events", personaId] });
    }
  });
}

export function useReuseEvidence(personaId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => apiPost(`/evidence/${id}/reuse`, personaId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["relationships", personaId] });
      qc.invalidateQueries({ queryKey: ["events", personaId] });
      qc.invalidateQueries({ queryKey: ["audit-tests", personaId] });
    }
  });
}

export function useSubmitRCSA(personaId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => apiPost(`/rcsa/${id}/submit`, personaId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["rcsa", personaId] });
      qc.invalidateQueries({ queryKey: ["controls", personaId] });
      qc.invalidateQueries({ queryKey: ["risks", personaId] });
      qc.invalidateQueries({ queryKey: ["dashboard", personaId] });
    }
  });
}

export function useFailAuditTest(personaId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => apiPost(`/audit-tests/${id}/fail`, personaId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["audit-tests", personaId] });
      qc.invalidateQueries({ queryKey: ["findings", personaId] });
      qc.invalidateQueries({ queryKey: ["issues", personaId] });
      qc.invalidateQueries({ queryKey: ["action-plans", personaId] });
      qc.invalidateQueries({ queryKey: ["dashboard", personaId] });
    }
  });
}
