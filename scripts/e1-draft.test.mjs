import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import test from "node:test";

// Regression guard for one published inert draft. Never parse a run request here.
const read = (path) => readFileSync(new URL(`../${path}`, import.meta.url));
const digest = (data) => createHash("sha256").update(data).digest("hex");
const bytes = read("docs/E1_MANIFEST_DRAFT.json");
const draft = JSON.parse(bytes);

test("E1 draft and both scope documents remain byte-bound", () => {
  const hash = digest(bytes);
  assert.equal(hash, "2c52ee8bed3c36ef922f5f7db05c7148e7f435e0b6422192b6b88335d4428753");
  assert.ok(read("docs/E1_READINESS.md").includes(hash));
  for (const path of [
    "docs/E1_AUTHORIZATION_PROPOSAL.md",
    "docs/MACOS_INSTALLATION_I2B3_SUPERVISOR_AUTHORITY_EPOCH_EXPERIMENT.md",
  ]) {
    assert.equal(digest(read(path)), draft.scopeSha256[path]);
  }
});

function checkDraft(value) {
  assert.equal(value.authorized, false);
  assert.equal(value.status, "BLOCKED");
  assert.deepEqual(value.allowedCommands, []);
  assert.deepEqual(value.excludedCases, ["E1-13"]);
  assert.deepEqual(
    value.cases.map((row) => row.id),
    [9, 10, 11, 12, 1, 2, 3, 4, 5, 6, 7, 8, 14, 15].map((n) => `E1-${String(n).padStart(2, "0")}`),
  );
  const { roles, ...session } = value.requiredBeforeDecision;
  assert.ok(Object.values(session).every((field) => field === null));
  assert.deepEqual(
    roles.map(({ role }) => role),
    ["currentSupervisor", "legacySupervisor", "currentCoordinator"],
  );
  for (const { role, ...bindings } of roles) {
    assert.ok(
      Object.values(bindings).every((field) => field === null),
      role,
    );
  }
  const history = value.historicalOnly.roles;
  assert.deepEqual(
    history.map(({ scope }) => scope),
    ["probe", "probe", "static-only"],
  );
  assert.equal(history[0].reportedEntitlementsSha256, null);
}

test("E1 historical observations never fill a current grant", () => {
  checkDraft(draft);
  for (const mutate of [
    (d) => {
      d.authorized = true;
    },
    (d) => d.allowedCommands.push("placeholder"),
    (d) => d.cases.reverse(),
    (d) => d.cases.push({ id: "E1-13" }),
    (d) => {
      d.historicalOnly.roles[2].scope = "probe";
    },
    (d) => {
      d.requiredBeforeDecision.sessionId = "placeholder";
    },
    (d) => {
      d.requiredBeforeDecision.roles[0].effectiveEntitlementsSha256 =
        d.historicalOnly.roles[0].requestFileSha256;
    },
    (d) => {
      d.historicalOnly.roles[0].reportedEntitlementsSha256 = "0".repeat(64);
    },
  ]) {
    const copy = structuredClone(draft);
    mutate(copy);
    assert.throws(() => checkDraft(copy), assert.AssertionError);
  }
});
