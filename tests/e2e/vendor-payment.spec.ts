import { expect, test } from "@playwright/test";

test.beforeEach(async ({ request }) => {
  await request.post("http://localhost:8080/demo/reset", {
    headers: { "x-persona-id": "usr-admin" }
  });
});

test("Vendor Payment Management integrated demo flow", async ({ page }) => {
  await page.goto("/");

  await expect(page.getByTestId("view-title")).toContainText("Executive Command Center");

  await page.getByTestId("nav-controls").click();
  await expect(page.getByTestId("control-detail")).toContainText("Duplicate invoice detection");

  await page.getByTestId("persona-select").selectOption("usr-owner");
  await page.getByTestId("nav-tasks").click();
  await page.getByTestId("task-submit-rcsa").click();
  await expect(page.getByTestId("toast")).toContainText("RCSA submitted");

  await page.getByTestId("nav-controls").click();
  await expect(page.getByTestId("impact-panel")).toContainText("Above appetite");
  await expect(page.getByTestId("impact-panel")).toContainText("At risk");

  await page.getByTestId("persona-select").selectOption("usr-auditor-a");
  await page.getByTestId("nav-evidence").click();
  await page.getByTestId("reuse-evidence").click();
  await expect(page.getByTestId("toast")).toContainText("Evidence reused");

  await page.getByTestId("nav-audit").click();
  await page.getByTestId("audit-view-fail-test").click();
  await expect(page.getByTestId("toast")).toContainText("finding, issue and action plan");

  await page.getByTestId("nav-controls").click();
  await expect(page.getByTestId("impact-panel")).toContainText("Duplicate invoice detection exceptions");

  await page.getByTestId("nav-events").click();
  await expect(page.getByTestId("event-ledger")).toContainText("FindingCreated");
  await expect(page.getByTestId("event-ledger")).toContainText("IssueCreated");
});

test("ABAC denial is visible and evented", async ({ page }) => {
  await page.goto("/");
  await page.getByTestId("persona-select").selectOption("usr-auditor-a");
  await page.getByTestId("nav-events").click();
  await page.getByTestId("abac-probe").click();
  await expect(page.getByTestId("toast")).toContainText("finding is not visible");
  await expect(page.getByTestId("event-ledger")).toContainText("UserAccessDenied");
});

test("MVP operations workbench supports create, import, export and relationship approval", async ({ page }) => {
  await page.goto("/");
  await page.getByTestId("nav-controls").click();

  await page.getByLabel("Object title").fill("Automated sanctions screening control");
  await page.getByRole("button", { name: "Create Risk" }).click();
  await expect(page.getByTestId("toast")).toContainText("Risk created");

  await expect(page.getByRole("button", { name: "Create Control" })).toBeEnabled();
  await page.getByRole("button", { name: "Create Control" }).click();
  await expect(page.getByTestId("toast")).toContainText("Control created");

  await page.getByTestId("nav-dataops").click();
  await page.getByRole("button", { name: "Import Controls" }).click();
  await expect(page.getByTestId("toast")).toContainText("Control import completed");

  await page.getByTestId("nav-events").click();
  await page.getByRole("textbox", { name: "Search" }).fill("bank account");
  await page.getByRole("button", { name: "Run search" }).click();
  await expect(page.getByText("Imported vendor bank account change review")).toBeVisible();

  await page.getByTestId("nav-compliance").click();
  await page.getByRole("button", { name: "Create Mapping" }).click();
  await expect(page.getByTestId("toast")).toContainText("Pending relationship created");

  await page.getByRole("button", { name: "Approve Mapping" }).click();
  await expect(page.getByTestId("toast")).toContainText("Relationship approved");

  await page.getByTestId("nav-dataops").click();
  await page.getByRole("button", { name: "Export Report" }).click();
  await expect(page.getByTestId("toast")).toContainText("Export completed and logged");

  await page.getByTestId("nav-events").click();
  await expect(page.getByTestId("event-ledger")).toContainText("ExportPerformed");
});

test("Foundation hardening endpoints support evidence URLs, timeline, permissions and health", async ({ page, request }) => {
  const health = await request.get("http://localhost:8080/health/deep");
  expect(health.ok()).toBeTruthy();
  expect((await health.json()).data.status).toBe("deep-ready");

  const metrics = await request.get("http://localhost:8080/metrics");
  expect(await metrics.text()).toContain("nexusgrc_http_requests_total");

  const permission = await request.get("http://localhost:8080/permissions/check?action=read&objectType=Control&objectId=ctrl-duplicate-invoice&region=Region A", {
    headers: { "x-persona-id": "usr-owner" }
  });
  expect((await permission.json()).data.allowed).toBe(true);

  const upload = await request.post("http://localhost:8080/evidence/ev-duplicate-report/upload-url", {
    headers: { "x-persona-id": "usr-owner" }
  });
  expect((await upload.json()).data.uploadUrl).toContain("localhost:9000");

  const download = await request.post("http://localhost:8080/evidence/ev-duplicate-report/download-url", {
    headers: { "x-persona-id": "usr-auditor-a" }
  });
  expect((await download.json()).data.downloadUrl).toContain("localhost:9000");

  const timeline = await request.get("http://localhost:8080/objects/Evidence/ev-duplicate-report/timeline", {
    headers: { "x-persona-id": "usr-admin" }
  });
  expect(JSON.stringify((await timeline.json()).data)).toContain("EvidenceDownloaded");

  await page.goto("/");
  await page.getByTestId("nav-evidence").click();
  await page.getByTestId("upload-url").click();
  await expect(page.getByTestId("toast")).toContainText("Evidence upload URL issued");
  await page.getByTestId("download-url").click();
  await expect(page.getByTestId("toast")).toContainText("Evidence download URL issued");
});
