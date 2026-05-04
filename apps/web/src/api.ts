export const API_BASE_URL = import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080";

export type Persona = {
  id: string;
  name: string;
  role: string;
  persona: string;
  region: string;
  businessUnit: string;
};

export type Kpi = { label: string; value: number; tone: "neutral" | "warning" | "danger" };
export type Risk = {
  id: string;
  title: string;
  description: string;
  ownerName: string;
  businessUnit: string;
  region: string;
  category: string;
  inherentScore: number;
  residualScore: number;
  exposure: string;
  trend: string;
  status: string;
};
export type Control = {
  id: string;
  title: string;
  description: string;
  ownerId: string;
  ownerName: string;
  businessUnit: string;
  region: string;
  type: string;
  frequency: string;
  automation: string;
  keyControl: boolean;
  status: string;
  effectiveness: string;
  relationshipCount: number;
};
export type Obligation = {
  id: string;
  title: string;
  requirement: string;
  source: string;
  domain: string;
  jurisdiction: string;
  status: string;
  coverage: string;
  region: string;
};
export type Relationship = {
  id: string;
  sourceType: string;
  sourceId: string;
  sourceTitle: string;
  targetType: string;
  targetId: string;
  targetTitle: string;
  relationshipType: string;
  status: string;
  metadata: Record<string, unknown>;
};
export type Task = {
  id: string;
  objectType: string;
  objectId: string;
  title: string;
  description: string;
  assignee: string;
  priority: string;
  status: string;
  dueAt: string;
};
export type Evidence = {
  id: string;
  title: string;
  description: string;
  fileName: string;
  sensitivity: string;
  region: string;
  businessUnit: string;
  version: string;
  checksum: string;
  status: string;
};
export type EventRecord = {
  id: string;
  eventType: string;
  aggregateType: string;
  aggregateId: string;
  actor: string;
  payload: Record<string, unknown>;
  occurredAt: string;
};
export type Finding = {
  id: string;
  title: string;
  description: string;
  severity: string;
  status: string;
  owner: string;
  region: string;
  businessUnit: string;
  control: string;
  risk: string;
  obligation: string;
  auditTest?: string;
};
export type Issue = {
  id: string;
  sourceType: string;
  sourceId: string;
  title: string;
  description: string;
  severity: string;
  status: string;
  owner: string;
  dueAt: string;
  region: string;
  businessUnit: string;
};
export type ActionPlan = {
  id: string;
  issueId: string;
  title: string;
  description: string;
  owner: string;
  status: string;
  dueAt: string;
};
export type AuditTest = {
  id: string;
  title: string;
  procedure: string;
  requestedEvidence: string;
  result: string;
  conclusion: string;
  status: string;
  region: string;
  control: string;
  controlId?: string;
};
export type AuditEngagement = {
  id: string;
  title: string;
  scope: string;
  status: string;
  riskBasedReason: string;
  startsAt: string;
  endsAt: string;
  region: string;
  businessUnit: string;
};
export type RCSA = {
  id: string;
  control: string;
  assignee: string;
  status: string;
  rating: string;
  dueAt: string;
};
export type PolicyDecision = {
  id: string;
  actor: string;
  action: string;
  objectType: string;
  objectId: string;
  decision: string;
  reason: string;
  createdAt: string;
};
export type ObjectSummary = {
  objectType: string;
  id: string;
  title: string;
  relationshipCount: number;
  eventCount: number;
  openTaskCount: number;
};
export type EvidenceURL = {
  method: "GET" | "PUT";
  uploadUrl?: string;
  downloadUrl?: string;
  expiresAt: string;
};
export type Dashboard = {
  kpis: Kpi[];
  topRisks: Risk[];
  controlHealth: Control[];
  scenario: string;
};
export type ControlImpact = {
  control: Control;
  risks: Risk[];
  obligations: Obligation[];
  findings: Finding[];
  issues: Issue[];
};

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

let accessToken = "";

export function setAccessToken(token: string) {
  accessToken = token;
}

export async function login(personaId: string): Promise<{ accessToken: string; expiresAt: string; persona: Persona }> {
  const response = await fetch(`${API_BASE_URL}/auth/login`, {
    method: "POST",
    headers: {
      "content-type": "application/json",
      "x-persona-id": personaId
    },
    body: JSON.stringify({ personaId })
  });
  const payload = await readResponse<{ accessToken: string; expiresAt: string; persona: Persona }>(response);
  setAccessToken(payload.accessToken);
  return payload;
}

export async function apiGet<T>(path: string, personaId: string): Promise<T> {
  const response = await fetch(`${API_BASE_URL}${path}`, {
    headers: authHeaders(personaId)
  });
  return readResponse<T>(response);
}

export async function apiPost<T>(path: string, personaId: string, body?: unknown): Promise<T> {
  const response = await fetch(`${API_BASE_URL}${path}`, {
    method: "POST",
    headers: {
      "content-type": "application/json",
      ...authHeaders(personaId)
    },
    body: body === undefined ? undefined : JSON.stringify(body)
  });
  return readResponse<T>(response);
}

export async function apiPatch<T>(path: string, personaId: string, body?: unknown): Promise<T> {
  const response = await fetch(`${API_BASE_URL}${path}`, {
    method: "PATCH",
    headers: {
      "content-type": "application/json",
      ...authHeaders(personaId)
    },
    body: body === undefined ? undefined : JSON.stringify(body)
  });
  return readResponse<T>(response);
}

function authHeaders(personaId: string): HeadersInit {
  return {
    "x-persona-id": personaId,
    ...(accessToken ? { authorization: `Bearer ${accessToken}` } : {})
  };
}

async function readResponse<T>(response: Response): Promise<T> {
  const payload = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw new ApiError(response.status, payload.detail || payload.title || "Request failed");
  }
  return payload.data as T;
}
