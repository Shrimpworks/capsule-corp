import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { readFile } from "node:fs/promises";
import test from "node:test";
import { projectDraft } from "./index.js";

const cases: { id: string; proposalBase64: string; expected: unknown }[] = JSON.parse(
  await readFile(
    new URL("../../../schemas/conformance/draft-projection-v0/cases.json", import.meta.url),
    "utf8",
  ),
);
function project(id: string) {
  const vector = cases.find((entry) => entry.id === id);
  assert.ok(vector, id);
  return projectDraft(Buffer.from(vector.proposalBase64, "base64"));
}
function draft(id: string) {
  const result = project(id);
  assert.equal(result.kind, "draft");
  return result;
}

test("every Swift known answer matches the public protocol export", () => {
  assert.equal(new Set(cases.map(({ id }) => id)).size, cases.length);
  for (const { id, expected } of cases) assert.deepEqual(project(id), expected, id);
});

test("hello exposes only local draft fields and exact commitments", () => {
  assert.deepEqual(draft("hello"), {
    version: "capsule.draft-projection/v0",
    kind: "draft",
    status: "Unregistered draft",
    runtimeProfile: "bun-data@1",
    source: {
      entrypoint: "main.mjs",
      display: "export default function (input) { return input; }\\n",
      byteLength: 50,
      sha256: "af51632fb076ba7d75a6f99652b02b1c6bb1356f25399812356d78add4fbcebf",
    },
    input: {
      byteLength: 19,
      sha256: "9b2d43affbf49a367028df2e1414f84c0e099ac98c3d54a8a80157fd7771af25",
    },
    requestedCapabilities: {
      inlineJsonInput: "primary-data",
      inlineJsonOutput: "transformed-json",
    },
    limits: { wallTimeMs: 5000, wallTimeOrigin: "requested", outputMaxBytes: 65536 },
    unavailableReason:
      "Registration, approval, signing and launch are unavailable for local drafts.",
  });
});

test("bytewise escapes are reversible and canonical input commits to sorted compact JSON", () => {
  assert.equal(
    draft("escaped-source").source.display,
    String.raw`\\\n\r\t\x3c\x3e\x26\x22\x27\x60\x00\x7f \xc3\xa9\xe2\x80\xae`,
  );
  const canonical = String.raw`{"a":"é\u000a","z":[null,true,12]}`;
  assert.deepEqual(draft("canonical-input").input, {
    byteLength: Buffer.byteLength(canonical),
    sha256: createHash("sha256").update(canonical).digest("hex"),
  });
});

test("limits count bytes and distinguish defaults from exact requests", () => {
  const { source } = draft("source-max");
  assert.equal(source.byteLength, 262144);
  assert.equal(source.display.length, 1048576);
  assert.equal(draft("input-max").input.byteLength, 262144);
  assert.deepEqual(draft("default-wall").limits, {
    wallTimeOrigin: "trusted-default",
    wallTimeMs: 5000,
    outputMaxBytes: 65536,
  });
  assert.equal(draft("max-wall").limits.wallTimeMs, 10000);
});

test("refusals never echo content or silently clamp", () => {
  for (const [id, classification, code] of [
    ["empty", "MALFORMED", "EMPTY"],
    ["malformed-json", "MALFORMED", "SYNTAX"],
    ["invalid-utf8", "MALFORMED", "UTF8"],
    ["source-over", "SEMANTIC", "SOURCE_FILE_BYTES"],
    ["input-over", "SEMANTIC", "INLINE_INPUT_BYTES"],
    ["over-wall", "POLICY", "WALL_TIME_CEILING"],
    ["host-path", "UNSUPPORTED", "UNKNOWN_FIELD"],
    ["network", "UNSUPPORTED", "UNKNOWN_FIELD"],
    ["packages", "UNSUPPORTED", "UNKNOWN_FIELD"],
    ["registration", "UNSUPPORTED", "UNKNOWN_FIELD"],
  ] as const) {
    assert.deepEqual(project(id), {
      version: "capsule.draft-projection/v0",
      kind: "refusal",
      classification,
      code,
    });
  }
});
