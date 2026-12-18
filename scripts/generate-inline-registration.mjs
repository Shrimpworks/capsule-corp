import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdir, readFile, writeFile } from "node:fs/promises";
import { sha256Hex } from "./lib/fixture-bytes.mjs";

// Fixture notation only. No serialization or length prefix is added to native data.
const root = new URL("../schemas/conformance/", import.meta.url);
const read = (path) => readFile(new URL(path, root));
const ordinary = await read("v0/job-proposal/ordinary.json");
const alternate = Buffer.from(
  ordinary.toString().replace("return value;", "return 1 < 2;").replace("rocket:", "planet:"),
);
const data = (bytes) => `d:${bytes.toString("hex")}`;
const hex = (s) => Buffer.from(s.slice(2), "hex");
const repeat = (byte, n) => data(Buffer.alloc(n, byte));
const common = {
  "protocol-version": "u:0",
  "method-version": "u:1",
  "message-tag": "u:6",
  "request-id": repeat(1, 16),
};
const entries = (o) =>
  Object.entries(o).map(([name, value]) => ({ key: `capsule.${name}`, value }));
async function specimen(input, sequence = 1) {
  const planResult = JSON.parse(
    execFileSync(process.execPath, ["scripts/offline-preview-planner.mjs", "--custody-v1"], {
      input,
    }),
  );
  const bytes = (k) => Buffer.from(planResult[k], "base64");
  const roles = await read("authority-plane-v0/role-bindings.bin");
  roles.set(Buffer.from(sha256Hex(bytes("manifest")), "hex"), 49);
  roles.set(bytes("inlineDigest"), 81);
  const registration = await read("v0/plan-registration/ordinary.cbor");
  // Ordinary preferred-CBOR map: labels 3 (ID), 4 (sequence), 5 (plan digest).
  registration.fill(0x32 + sequence, 33, 49);
  registration[50] = sequence;
  registration.set(Buffer.from(sha256Hex(bytes("plan")), "hex"), 54);
  return {
    request: entries({
      ...common,
      "installation-id": repeat(0x11, 16),
      "epoch-sequence": "u:7",
      "epoch-digest": repeat(0x22, 32),
      audience: "s:capsule.execution-supervisor.local.v0",
      purpose: "s:capsule.ipc.register-plan.v1",
      "execution-plan": data(bytes("plan")),
      "role-bindings": data(roles),
      "source-manifest": data(bytes("manifest")),
      source: data(bytes("source")),
      "inline-input": data(bytes("input")),
    }),
    reply: entries({
      ...common,
      status: "u:0",
      reason: "u:0",
      "plan-registration": data(registration),
    }),
    locator: repeat(0x32 + sequence, 16),
  };
}
const a = await specimen(ordinary),
  b = await specimen(alternate);
const retry = (await specimen(ordinary, 2)).reply;
const refusal = entries({ ...common, status: "u:8", reason: "u:12" });
const field = (list, key) => list.find((f) => f.key === `capsule.${key}`).value;
for (const [key, path] of Object.entries({
  "execution-plan": "execution-plan.cbor",
  "role-bindings": "role-bindings.bin",
  "source-manifest": "source-manifest.cbor",
  source: "main.mjs",
})) {
  assert.equal(field(a.request, key), data(await read(`authority-plane-v0/${path}`)));
}
assert.equal(
  field(a.request, "inline-input"),
  data(await read("v0/canonical-inline-input/ordinary.json")),
);
const limits = {
  "execution-plan": 65536,
  "role-bindings": 562,
  "source-manifest": 95,
  source: 262144,
  "inline-input": 262144,
};
const cap = Object.values(limits).reduce((x, y) => x + y, 0);
assert.equal(cap, 590481);
assert.equal(cap - limits["inline-input"], 328337);
const sizes = (o) => Object.fromEntries(Object.entries(o).map(([k, n]) => [k, `zero:${n}`]));
const cases = [];
function add(name, patch, expected = "refuse", side = "request") {
  cases.push({ name, side, patch: entries(patch), expected });
}
add("all maxima", sizes(limits), "shape");
for (const [k, n] of Object.entries(limits)) {
  add(`${k} over alone`, sizes({ [k]: n + 1 }), "header");
  add(`${k} aggregate plus one`, sizes({ ...limits, [k]: n + 1 }), "header");
  add(`${k} missing`, { [k]: "omit" }, "header");
  const other = field(b.request, k);
  assert.equal(other.length, field(a.request, k).length);
  assert.notEqual(other, field(a.request, k));
  add(`${k} crossed`, { [k]: other });
  const value = hex(field(a.request, k));
  const i = value.findIndex(
    (v, j) => j > 0 && v !== value[j - 1] && j >= Math.floor(value.length / 2),
  );
  assert(i > 0);
  [value[i - 1], value[i]] = [value[i], value[i - 1]];
  add(`${k} swapped`, { [k]: data(value) });
}
add("mixed maxima", sizes({ source: 262144, "inline-input": 262144 }), "shape");
add("missing review", {
  "role-bindings": data(hex(field(a.request, "role-bindings")).fill(0, 146, 178)),
});
add("wrong type", { source: "s:main.mjs" }, "header");
add("extra authority", { "registration-id": a.locator }, "header");
add("duplicate", { "inline-input": "duplicate" }, "header");
add("stale epoch", { "epoch-sequence": "u:6" }, "header");
add("zero correlation", { "request-id": repeat(0, 16) }, "header");
add(
  "downgrade",
  {
    "method-version": "u:0",
    "message-tag": "u:2",
    purpose: "s:capsule.ipc.register-plan.v0",
    "inline-input": "omit",
  },
  "header",
);
for (const [k, v] of Object.entries({
  "method-version": "u:0",
  "message-tag": "u:2",
  purpose: "s:capsule.ipc.register-plan.v0",
  audience: "s:capsule.daemon.local.v0",
}))
  add(`wrong ${k}`, { [k]: v }, "header");
for (const input of ["{", "{} ", '{"a":0,"a":0}', "1.0"])
  add(`invalid input ${input}`, { "inline-input": data(Buffer.from(input)) });
// Keep all digest and length commitments consistent. Canonical JSON must
// still be checked, even if the caller can replace the entire projection.
const original = hex(field(a.request, "inline-input"));
const bad = Buffer.from(original.toString().replace("[3,0,-2", "[3,0, 2"));
assert.equal(bad.length, original.length);
const rebind = (key) => {
  const value = hex(field(a.request, key));
  const pos = value.indexOf(Buffer.from(sha256Hex(original), "hex"));
  assert(pos >= 0);
  value.set(Buffer.from(sha256Hex(bad), "hex"), pos);
  return data(value);
};
add("noncanonical with recomputed commitments", {
  "inline-input": data(bad),
  "execution-plan": rebind("execution-plan"),
  "role-bindings": rebind("role-bindings"),
});
add("bad UTF8", { "inline-input": "d:ff" });
add("trailing plan", { "execution-plan": `${field(a.request, "execution-plan")}00` });
add("indefinite manifest", {
  "source-manifest": `d:bf${field(a.request, "source-manifest").slice(4)}`,
});
const over = hex(field(a.request, "execution-plan"));
const offset = over.indexOf(Buffer.from("1419138815", "hex"));
assert(offset > 0);
over.writeUInt16BE(10001, offset + 2);
add("above trusted ceiling", { "execution-plan": data(over) });
for (const [name, value, expected] of [
  ["reply maximum", "zero:4096", "shape"],
  ["reply over", "zero:4097", "header"],
  ["wrong plan", field(b.reply, "plan-registration"), "refuse"],
  ["zero ID", data(hex(field(a.reply, "plan-registration")).fill(0, 33, 49)), "refuse"],
  ["trailing registration", `${field(a.reply, "plan-registration")}00`, "refuse"],
  ["locator alone", a.locator, "refuse"],
])
  add(name, { "plan-registration": value }, expected, "reply");
add("wrong correlation", { "request-id": repeat(2, 16) }, "header", "reply");
add("refusal carrying registration", { status: "u:1" }, "header", "reply");
const flows = [
  { name: "cancel before", cancel: "before", commits: 0, delivered: 0 },
  { name: "cancel after", cancel: "after", commits: 1, delivered: 0 },
  { name: "deadline", elapsed: 5000, commits: 0, delivered: 0 },
  { name: "last millisecond", elapsed: 4999, commits: 1, delivered: 1 },
  { name: "lose and retry", lost: true, retry: true, commits: 2, delivered: 1 },
];
// The aggregate edge is synthetic: it cannot be reached by four calls per
// service at the current Broker maxima. Also exercise reachable slot pressure.
const capacity = [
  {
    name: "four registrations plus four approvals",
    held: 4 * cap + 3 * 528,
    count: 7,
    service: 3,
    busy: false,
    charge: 528,
    accept: true,
  },
  {
    name: "fifth daemon",
    held: 4 * cap,
    count: 4,
    service: 4,
    busy: false,
    charge: cap,
    accept: false,
  },
  {
    name: "cancelled connection still held",
    held: cap,
    count: 1,
    service: 1,
    busy: true,
    charge: cap,
    accept: false,
  },
  {
    name: "connection returned",
    held: 0,
    count: 0,
    service: 0,
    busy: false,
    charge: cap,
    accept: true,
  },
  {
    name: "count exhausted",
    held: 4 * cap + 4 * 528,
    count: 8,
    service: 4,
    busy: false,
    charge: 16,
    accept: false,
  },
  {
    name: "aggregate exact",
    held: 2036215,
    count: 7,
    service: 3,
    busy: false,
    charge: cap,
    accept: true,
  },
  {
    name: "aggregate plus one",
    held: 2036216,
    count: 7,
    service: 3,
    busy: false,
    charge: cap,
    accept: false,
  },
];
const out = new URL("inline-registration-v1/", root);
const rendered = `${JSON.stringify({ a, b, retry, refusal, cases, flows, capacity }, null, 2)}\n`;
const vectorPath = new URL("vectors.json", out);
if (process.argv.includes("--check")) {
  if ((await readFile(vectorPath, "utf8")) !== rendered)
    throw Error("stale inline registration vectors");
} else {
  await mkdir(out, { recursive: true });
  await writeFile(vectorPath, rendered);
}
console.log("RegisterPlanV1:", cases.length, "mutations,", flows.length, "delivery cases");
