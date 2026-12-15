import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import test from "node:test";
import { auditOutcome } from "./review/app.mjs";
import { generate, generateWalkthrough, renderWalkthrough } from "./review/build.mjs";

test("only the known pair and recovered completion can be displayed", () => {
  const html = generateWalkthrough();
  const data = Buffer.from(
    html.match(/const report=JSON.parse\(atob\("([\w+/=]+)"\)/)[1],
    "base64",
  );
  const report = JSON.parse(data);
  assert.equal(renderWalkthrough(data), html);
  assert.deepEqual(Object.keys(report), [
    "Views",
    "Attempt",
    "Completion",
    "Operations",
    "Receipt",
  ]);
  assert.deepEqual(report.Operations, ["prepare", "create", "start", "observe", "stop", "destroy"]);
  assert.match(report.Completion, /^[a-f0-9]{64}$/);
  assert.match(report.Attempt, /^[a-f0-9]{32}$/);
  comparePublicProjections(report.Views);
  const [first, second] = report.Views;
  for (const view of report.Views) {
    assert.equal(view.ApprovalEligible, false);
    for (const status of ["ready", "pending", "cancel", "decline", "expired"])
      assert.equal(auditOutcome(view, status, report), null);
  }
  const { receipt } = auditOutcome(first, "approve", report);
  assert.deepEqual(Object.keys(receipt), [
    "Registration",
    "Plan",
    "Manifest",
    "Result",
    "ResultDigest",
    "TranscriptDigest",
    "Bytes",
    "Sequence",
  ]);
  assert.equal(receipt.Registration, first.RegistrationIDHex);
  assert.equal(receipt.Plan, first.PlanDigestHex);
  assert.equal(receipt.Manifest, first.Source.ManifestDigestHex);
  assert.equal(receipt.Result, JSON.stringify({ fixture: true }));
  assert.equal(receipt.Bytes, Buffer.byteLength(receipt.Result));
  assert.equal(receipt.Sequence, 1);
  assert.equal(receipt.ResultDigest, createHash("sha256").update(receipt.Result).digest("hex"));
  assert.match(receipt.TranscriptDigest, /^[a-f0-9]{64}$/);
  const damaged = auditOutcome(first, "approve", report, true);
  const refusal = auditOutcome(second, "approve", report);
  assert.equal(damaged.title, "Recovery failed");
  assert.equal(refusal.title, "Approval refused");
  for (const outcome of [damaged, refusal]) {
    assert.equal(outcome.receipt, undefined);
    for (const field of [report.Attempt, report.Completion, receipt.ResultDigest, receipt.Result])
      assert.ok(!JSON.stringify(outcome).includes(field));
  }
  assert.deepEqual(auditOutcome(first, "approve", report).receipt, receipt);
  for (const key of Object.keys(receipt)) {
    const changed = { ...report, Receipt: { ...receipt, [key]: "changed" } };
    assert.throws(() => renderWalkthrough(Buffer.from(JSON.stringify(changed))), /Unexpected/);
    if (["Registration", "Plan", "Manifest"].includes(key))
      assert.throws(() => auditOutcome(first, "approve", changed));
  }
  assert.throws(() =>
    auditOutcome({ ...first, RegistrationIDHex: second.RegistrationIDHex }, "approve", report),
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

// These are separate registrations of the same public cases. Only the
// walkthrough uses the registration ID bound by the public signature.
function comparePublicProjections(walkthrough) {
  const encoded = generate().match(/mount\(JSON\.parse\(atob\("([\w+/=]+)"\)/)?.[1];
  assert.ok(encoded);
  const review = JSON.parse(Buffer.from(encoded, "base64"));
  const canonical = readFileSync(
    new URL("../schemas/conformance/v0/canonical-inline-input/ordinary.json", import.meta.url),
    "utf8",
  );
  const cases = [canonical, canonical.replace("rocket:", "planet:")];
  assert.equal(review.length, cases.length);
  assert.equal(walkthrough.length, cases.length);
  for (const [i, input] of cases.entries()) {
    const { RegistrationIDHex: reviewID, ...preview } = review[i];
    const { RegistrationIDHex: attemptID, ...attempt } = walkthrough[i];
    assert.notEqual(reviewID, attemptID);
    assert.deepEqual(preview, attempt);
    assert.equal(preview.InlineJSON.ContentBytesShown, false);
    assert.equal(preview.InlineJSON.ByteLength, Buffer.byteLength(input));
    assert.equal(preview.InlineJSON.DigestHex, createHash("sha256").update(input).digest("hex"));
  }
}
