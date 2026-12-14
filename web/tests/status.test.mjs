import { randomUUID } from "node:crypto";
import test from "node:test";
import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { chromium } from "playwright";

async function start(t, fault = "") {
  const token = randomUUID();
  const server = spawn(
    "./bin/controlplane",
    ["-port", "0", "-db", ":memory:", "-probe-fault", fault],
    {
      env: { ...process.env, WHITE_CELL_TOKEN: token },
      cwd: new URL("../../", import.meta.url),
      stdio: ["ignore", "ignore", "pipe"],
    },
  );
  t.after(() => server.kill());
  const [startup] = await once(server.stderr, "data");
  assert.match(String(startup), /dashboard built: true/);
  const browser = await chromium.launch({ channel: "chromium" });
  t.after(() => browser.close());
  const page = await browser.newPage();
  page.setDefaultTimeout(5000);
  await page.goto(String(startup).match(/http:[^ ]+/)[0]);
  return { page, token };
}
test("health recovery, demo counts, decision inspector, incident lifecycle and audit filters", async (t) => {
  const { page, token } = await start(t);
  const status = page.getByRole("status");
  await status.getByText("Connected").waitFor();
  for (const width of [1280, 360]) {
    await page.setViewportSize({ width, height: 800 });
    assert.ok(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    );
  }
  const retry = page.getByRole("button", { name: "Check again" });
  await page.route("**/healthz", (route) => route.abort(), { times: 1 });
  await retry.click();
  await status.getByText("Unavailable").waitFor();
  await retry.click();
  await status.getByText("Connected").waitFor();
  const click = (name) =>
    page.getByRole("button", { name, exact: true }).click();
  await click("Run demo");
  await page.getByLabel("Analyst token").fill(token);
  await click("Unlock");
  await page.getByText("Event stream 13").waitFor();
  assert.deepEqual(await page.locator(".metrics b").allTextContents(), [
    "9",
    "2",
    "2",
    "2",
  ]);
  assert.ok(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  );
  await page.setViewportSize({ width: 1440, height: 960 });
  const events = await (
    await page.request.get(new URL("/api/events", page.url()).href)
  ).json();
  for (const e of events) {
    await click("Inspect " + e.event_id);
    await page.getByText(e.reason, { exact: true }).waitFor();
    assert.equal(await page.locator(".rule").count(), e.triggered_rules.length);
    if (e.decision === "block")
      await page.getByText("Containment verified").waitFor();
  }
  await click("Incidents");
  await click("Mark reviewed");
  await click("Close incident");
  await page.getByText("Incident · closed").waitFor();
  await page.reload();
  await click("Incidents");
  await page.getByText("Incident · closed").waitFor();
  await click("View identity history");
  await page
    .getByRole("combobox", { name: "Record type" })
    .selectOption("incident");
  await page.getByText("Audit records · 3").waitFor();
  await page.getByText(/Chain verified/).waitFor();
  await page.getByLabel("From UTC").fill("2099-01-01T00:00");
  await page.getByText("Audit records · 0").waitFor();
});

test("control probe failure escalates in the analyst queue", async (t) => {
  const { page, token } = await start(t, "control");
  const post = await page.request.post(new URL("/api/demo", page.url()).href, {
    data: {},
    headers: { Authorization: "Bearer " + token },
  });
  assert.ok(post.ok());
  await page.reload();
  await page.getByRole("button", { name: "Incidents", exact: true }).click();
  const summary = await (
    await page.request.get(new URL("/api/summary", page.url()).href)
  ).json();
  assert.deepEqual(summary, { allow: 9, flag: 2, block: 2, open: 4 });
  const incidents = await (
    await page.request.get(new URL("/api/incidents", page.url()).href)
  ).json();
  assert.equal(incidents.filter((e) => e.priority === "high").length, 2);
  await page.getByText("· HIGH").first().click();
  await page.getByText("Verification failed").waitFor();
  await page.getByText("High priority · open").waitFor();
});

test("first visit, token recovery, guided triage and multiple demo runs", async (t) => {
  const { page, token } = await start(t);
  const click = (name) =>
    page.getByRole("button", { name, exact: true }).click();
  await page.setViewportSize({ width: 360, height: 800 });
  await click("Flagged");
  await page.getByText("Fifth failed login", { exact: true }).waitFor();
  await click("Allowed");
  await page.getByText("Routine login").waitFor();
  await click("Blocked");
  await click("Run demo");
  await page.getByText("Where do I find my token?").click();
  await page.getByText("data/analyst.token", { exact: true }).waitFor();
  const field = page.getByLabel("Analyst token");
  await field.fill("invalid");
  await click("Unlock");
  await page.getByText(/token wasn’t accepted/).waitFor();
  assert.equal(await field.inputValue(), "");
  await field.fill(token);
  await click("Unlock");
  await click("Review flagged login");
  await page.getByRole("meter").waitFor();
  assert.equal(
    await page.getByRole("meter").getAttribute("aria-valuenow"),
    "50",
  );
  await click("Mark reviewed");
  await click("Close incident");
  await page.getByText("Incident · closed").waitFor();
  await click("Inspect blocked transfer");
  await page.getByText("Containment verified").waitFor();
  assert.equal(
    await page.getByRole("meter").getAttribute("aria-valuenow"),
    "70",
  );
  const runs = page.getByLabel("Simulation run");
  const first = await runs.inputValue();
  await click("Dismiss demo tips");
  await click("Guide");
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Run demo" })
    .click();
  await page.getByText("Demo complete").waitFor();
  assert.notEqual(await runs.inputValue(), first);
  await page.getByText("Event stream 13").waitFor();
  await runs.selectOption("");
  await page.getByText("Event stream 26").waitFor();
  await runs.selectOption(first);
  await page.getByText("Event stream 13").waitFor();
  await click("Lock");
  await click("Run demo");
  await field.fill("temporary-input");
  await page.keyboard.press("Escape");
  await click("Run demo");
  assert.equal(await field.inputValue(), "");
  await click("Cancel");
  assert.ok(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  );
});
