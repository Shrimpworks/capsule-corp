import { readFile, writeFile } from "node:fs/promises";
import { projectDraft } from "../packages/protocol/dist/draft-projection.js";

const destination = new URL(
  "../schemas/conformance/draft-projection-v0/cases.json",
  import.meta.url,
);
const hello = await readFile(new URL("../examples/jobs/hello.proposal.json", import.meta.url));
const base = JSON.parse(hello);
function proposal(overrides) {
  return Buffer.from(JSON.stringify({ ...base, ...overrides }));
}
function source(text) {
  return proposal({ source: { entrypoint: "main.mjs", files: { "main.mjs": text } } });
}
function input(value) {
  return proposal({ input: { ...base.input, value } });
}
// Four quoted strings, three commas and two brackets. Stay below the
// per-string cap so the canonical aggregate limit owns the refusal.
function inlineBytes(size) {
  const chunk = "a".repeat(65536);
  return input([chunk, chunk, chunk, "b".repeat(size - 13 - 3 * chunk.length)]);
}
const vectors = [
  ["hello", hello],
  ["empty", Buffer.alloc(0)],
  ["malformed-json", Buffer.from("{")],
  ["invalid-utf8", Buffer.from([0xff])],
  ["duplicate-key", Buffer.from('{"kind":1,"kind":2}')],
  ["escaped-source", source("\\\n\r\t<>&\"'`\0\x7f é\u202e")],
  ["source-max", source("é".repeat(131072))],
  ["source-over", source(`a${"é".repeat(131072)}`)],
  ["source-bom", source("\ufeffx")],
  ["canonical-input", input({ z: [null, true, 12], a: "é\n" })],
  ["input-max", inlineBytes(262144)],
  ["input-over", inlineBytes(262145)],
  ["default-wall", proposal({ requestedLimits: {} })],
  ["max-wall", proposal({ requestedLimits: { wallTimeMs: 10000 } })],
  ["over-wall", proposal({ requestedLimits: { wallTimeMs: 10001 } })],
  ["zero-wall", proposal({ requestedLimits: { wallTimeMs: 0 } })],
  ["unknown-profile", proposal({ runtimeProfile: "other@1" })],
  ["host-path", proposal({ source: { ...base.source, path: "/example" } })],
  [
    "extra-file",
    proposal({ source: { ...base.source, files: { ...base.source.files, "extra.mjs": "" } } }),
  ],
  ["packages", proposal({ packages: [] })],
  ["network", proposal({ network: true })],
  ["registration", proposal({ registrationId: "example" })],
];
const cases = vectors.map(([id, bytes]) => ({
  id,
  proposalBase64: bytes.toString("base64"),
  expected: projectDraft(bytes),
}));
const json = `${JSON.stringify(cases, null, 2)}\n`;
if (process.argv.length === 2) {
  await writeFile(destination, json);
} else if (process.argv.length === 3 && process.argv[2] === "--check") {
  if (!(await readFile(destination)).equals(Buffer.from(json))) {
    throw new Error(
      "Draft projections changed. Run node scripts/generate-draft-projection-fixtures.mjs",
    );
  }
} else {
  throw new Error("Expected no arguments or --check");
}
console.log(`Verified ${cases.length} draft projection cases`);
