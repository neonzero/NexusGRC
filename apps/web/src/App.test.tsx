import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { App } from "./App";

vi.stubGlobal("fetch", vi.fn(async (input: RequestInfo | URL) => {
  const url = String(input);
  const data = url.includes("/auth/personas")
    ? [{ id: "usr-admin", name: "Amina", role: "System Administrator", persona: "Administrator", region: "Global", businessUnit: "Enterprise" }]
    : url.includes("/dashboard")
      ? { kpis: [{ label: "Tracked risks", value: 1, tone: "neutral" }], topRisks: [], controlHealth: [], scenario: "Vendor Payment Management" }
      : url.includes("/controls/ctrl-duplicate-invoice/impact")
        ? { control: { id: "ctrl-duplicate-invoice", title: "Duplicate invoice detection", description: "Automated matching.", ownerName: "Sara", ownerId: "usr-owner", businessUnit: "Finance", region: "Region A", type: "Preventive", frequency: "Daily", automation: "Automated", keyControl: true, status: "Active", effectiveness: "Not tested", relationshipCount: 4 }, risks: [], obligations: [], findings: [], issues: [] }
        : [];
  return new Response(JSON.stringify({ data }), { status: 200, headers: { "content-type": "application/json" } });
}) as unknown as typeof fetch);

describe("App", () => {
  it("renders the navigable command center shell", async () => {
    render(<App />);
    expect(await screen.findByText("Executive Command Center")).toBeInTheDocument();
    expect(await screen.findByText("RCSA changes risk posture")).toBeInTheDocument();
    expect(await screen.findByText("Data Ops")).toBeInTheDocument();
  });
});
