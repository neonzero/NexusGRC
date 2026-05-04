import { useState } from "react";
import type { ReactNode } from "react";
import {
  ShieldCheck,
  GitBranch,
  UploadCloud,
  Activity,
  Workflow,
  AlertTriangle,
  ListChecks
} from "lucide-react";

const tabs = [
  { id: "overview", label: "Overview", icon: ShieldCheck },
  { id: "relationships", label: "Relationships", icon: GitBranch },
  { id: "evidence", label: "Evidence", icon: UploadCloud },
  { id: "timeline", label: "Timeline", icon: Activity },
  { id: "workflow", label: "Workflow", icon: Workflow },
  { id: "issues", label: "Issues & Actions", icon: AlertTriangle },
  { id: "audit", label: "Audit Trail", icon: ListChecks }
] as const;

type TabId = (typeof tabs)[number]["id"];

interface ObjectDetailShellProps {
  title: string;
  subtitle: string;
  status: string;
  children: Record<TabId, ReactNode>;
}

export function ObjectDetailShell({ title, subtitle, status, children }: ObjectDetailShellProps) {
  const [activeTab, setActiveTab] = useState<TabId>("overview");

  return (
    <div className="object-detail-shell">
      <header className="object-header">
        <div>
          <p className="eyebrow">{subtitle}</p>
          <h2 data-testid="object-title">{title}</h2>
        </div>
        <span className="status">{status}</span>
      </header>

      <nav className="object-tabs" aria-label="Object tabs">
        {tabs.map((tab) => (
          <button
            key={tab.id}
            type="button"
            data-testid={`tab-${tab.id}`}
            className={`object-tab ${activeTab === tab.id ? "active" : ""}`}
            onClick={() => setActiveTab(tab.id)}
          >
            <tab.icon size={16} />
            <span>{tab.label}</span>
          </button>
        ))}
      </nav>

      <section className="object-tab-content" data-testid={`tab-content-${activeTab}`}>
        {children[activeTab]}
      </section>
    </div>
  );
}
