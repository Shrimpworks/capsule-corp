import assert from "node:assert/strict";
import test from "node:test";
import { walkthroughSteps } from "./review/app.mjs";
import { generateWalkthrough, renderWalkthrough } from "./review/build.mjs";

test("only the known pair and recovered completion can be displayed", () => {
  const html = generateWalkthrough();
  const data = Buffer.from(
    html.match(/const report=JSON.parse\(atob\("([\w+/=]+)"\)/)[1],
    "base64",
  );
  const report = JSON.parse(data);
  assert.equal(renderWalkthrough(data), html);
  assert.deepEqual(Object.keys(report), ["Views", "Attempt", "Completion", "Operations"]);
  assert.deepEqual(report.Operations, ["prepare", "create", "start", "observe", "stop", "destroy"]);
  assert.match(report.Completion, /^[a-f0-9]{64}$/);
  assert.match(report.Attempt, /^[a-f0-9]{32}$/);
  const [first, second] = report.Views;
  for (const view of report.Views) {
    assert.equal(view.ApprovalEligible, false);
    for (const status of ["ready", "pending", "cancel", "decline", "expired"])
      assert.deepEqual(walkthroughSteps(view, status, report), []);
  }
  assert.match(walkthroughSteps(first, "approve", report).join(" "), /Cleanup confirmed/);
  assert.match(walkthroughSteps(second, "approve", report).join(" "), /refused/);
  assert.throws(() =>
    walkthroughSteps({ ...first, RegistrationIDHex: second.RegistrationIDHex }, "approve", report),
  );
  for (const change of [
    { Attempt: "" },
    { Operations: [] },
    { Views: [second, first] },
    { Completion: "changed" },
  ]) {
    assert.throws(
      () => renderWalkthrough(Buffer.from(JSON.stringify({ ...report, ...change }))),
      /Unexpected/,
    );
  }
  assert.match(html, /default-src 'none'/);
  assert.doesNotMatch(
    html,
    /\b(?:src|href|action)=|\.innerHTML|\beval\(|\bfetch\(|localStorage|sessionStorage/i,
  );
});
