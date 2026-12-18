// Offline typed dictionary projection. Only the two public M8 contexts are exercised.
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import test from "node:test";
import {
  constructExecutionPlan,
  createTrustedExecutionPlanBindings,
  createTrustedExecutionPlanDigest,
  createTrustedExecutionPlanInstallationId,
  createTrustedProfileRegistryContext,
  createTrustedUserPolicyContext,
  decodeJobProposal,
  resolveJobProposal,
  type TrustedExecutionPlanDigestRole,
} from "./index.js";
import {
  encodeCborByteString as b,
  encodeCborMapHeader,
  encodeCborText,
  encodeCborUnsigned as u,
} from "./internal-cbor-primitives.js";

type Field = { key: string; value: string };
type Pair = { request: Field[]; reply: Field[]; locator: string };
type Flow = {
  name: string;
  cancel?: string;
  elapsed?: number;
  lost?: boolean;
  retry?: boolean;
  commits: number;
  delivered: number;
};
const corpus = new URL("../../../schemas/conformance/", import.meta.url);
const proposal = readFileSync(new URL("v0/job-proposal/ordinary.json", corpus), "utf8");
const vectors: {
  retry: Field[];
  refusal: Field[];
  a: Pair;
  b: Pair;
  cases: { name: string; side: "request" | "reply"; patch: Field[]; expected: string }[];
  flows: Flow[];
  capacity: {
    name: string;
    held: number;
    count: number;
    service: number;
    busy: boolean;
    charge: number;
    accept: boolean;
  }[];
} = JSON.parse(readFileSync(new URL("inline-registration-v1/vectors.json", corpus), "utf8"));
const sha = (bytes: Uint8Array) => createHash("sha256").update(bytes).digest();
const data = (bytes: Uint8Array) => `d:${Buffer.from(bytes).toString("hex")}`;
const fields = (record: Record<string, string>) =>
  Object.entries(record).map(([key, value]) => ({ key: `capsule.${key}`, value }));
const fill = (n: number) => Buffer.alloc(32, n);
const installation = Buffer.alloc(16, 17);
const common = {
  "protocol-version": "u:0",
  "method-version": "u:1",
  "message-tag": "u:6",
  "request-id": data(Buffer.alloc(16, 1)),
};
const request = {
  ...common,
  "installation-id": data(installation),
  "epoch-sequence": "u:7",
  "epoch-digest": data(fill(34)),
  audience: "s:capsule.execution-supervisor.local.v0",
  purpose: "s:capsule.ipc.register-plan.v1",
};
const reply = { ...common, status: "u:0", reason: "u:0" };
function digest<R extends TrustedExecutionPlanDigestRole>(value: number, role: R) {
  return createTrustedExecutionPlanDigest(new Uint8Array(32).fill(value), role);
}
const bindings = createTrustedExecutionPlanBindings({
  installationId: createTrustedExecutionPlanInstallationId(new Uint8Array(16).fill(0x11)),
  epochSequence: 7,
  epochDigest: digest(0x22, "trust-epoch"),
  runtimeBundleManifestDigest: digest(0x55, "runtime-bundle-manifest"),
  profileReviewAttestationDigests: [
    digest(0x66, "profile-review-attestation"),
    digest(0x67, "profile-review-attestation"),
  ],
  profileRegistryEntryDigest: digest(0x77, "profile-registry-entry"),
  backendValidationRecordDigest: digest(0x88, "backend-validation-record"),
  backendConfigurationDigest: digest(0x99, "backend-configuration"),
  trustSnapshotDigest: digest(0xaa, "trust-snapshot"),
  policyDecisionDigest: digest(0xbb, "policy-decision"),
  expiresAt: 1_785_456_300,
});
function encode(raw: string, sequence = 1): Pair {
  const decoded = decodeJobProposal(Buffer.from(raw));
  assert(decoded.ok);
  const result = resolveJobProposal(
    decoded.proposal,
    createTrustedProfileRegistryContext([
      {
        alias: "fixture-active@1",
        status: "active",
        exactWallTimeMs: { minimum: 1, maximum: 10000 },
      },
    ]),
    createTrustedUserPolicyContext({ wallTimeMs: { trustedDefault: 5000, ceiling: 10000 } }),
  );
  assert(result.ok);
  const { source, inlineInput, planInputs } = result.resolved;
  const built = constructExecutionPlan(planInputs, bindings);
  assert(built.ok);
  const plan = built.plan.copyExactBytes();
  const manifest = Buffer.from(source.manifest.exactBytes.bytes);
  const input = Buffer.from(inlineInput.exactBytes.bytes);
  const roles = Buffer.concat([
    Buffer.of(0),
    installation,
    fill(34),
    sha(manifest),
    sha(input),
    fill(85),
    Buffer.of(2),
    fill(102),
    fill(103),
    Buffer.alloc(192),
    fill(119),
    fill(136),
    fill(153),
    fill(170),
    fill(187),
  ]);
  const id = Buffer.alloc(16, 50 + sequence);
  const registration = Buffer.concat([
    encodeCborMapHeader(10),
    u(1),
    encodeCborText("capsule.plan-registration"),
    u(2),
    u(0),
    u(3),
    b(id),
    u(4),
    u(sequence),
    u(5),
    b(sha(plan)),
    u(6),
    b(installation),
    u(7),
    u(7),
    u(8),
    b(fill(34)),
    u(9),
    b(Buffer.alloc(16, 85)),
    u(10),
    u(1785456300),
  ]);
  assert(source.files[0]);
  return {
    request: fields({
      ...request,
      "execution-plan": data(plan),
      "role-bindings": data(roles),
      "source-manifest": data(manifest),
      source: data(Uint8Array.from(source.files[0].utf8Bytes.bytes)),
      "inline-input": data(input),
    }),
    reply: fields({ ...reply, "plan-registration": data(registration) }),
    locator: data(id),
  };
}

function mutate(base: Field[], patch: Field[]) {
  const out = base.slice();
  for (const item of patch) {
    const index = out.findIndex((f) => f.key === item.key);
    if (item.value === "duplicate") out.push(out[index] as Field);
    else if (item.value === "omit") out.splice(index, 1);
    else {
      const value = item.value.startsWith("zero:")
        ? data(Buffer.alloc(Number(item.value.slice(5))))
        : item.value;
      out.splice(index < 0 ? out.length : index, 1, { key: item.key, value });
    }
  }
  return out;
}

const requestLimits: Record<string, [number, number]> = {
  "execution-plan": [1, 65536],
  "role-bindings": [562, 562],
  "source-manifest": [87, 95],
  source: [0, 262144],
  "inline-input": [1, 262144],
};
function decode(list: Field[], side: "request" | "reply", expected: Pair) {
  const headers = fields(side === "request" ? request : reply);
  const limits: Record<string, [number, number]> =
    side === "request" ? requestLimits : { "plan-registration": [1, 4096] };
  const map = new Map(list.map((f) => [f.key, f.value]));
  if (
    map.size !== list.length ||
    map.size !== headers.length + Object.keys(limits).length ||
    headers.some((f) => map.get(f.key) !== f.value)
  )
    return "header";
  let size = 0;
  for (const [key, [min, max]] of Object.entries(limits)) {
    const v = map.get(`capsule.${key}`);
    if (!v?.startsWith("d:")) return "header";
    const n = (v.length - 2) / 2;
    if (n < min || n > max || !Number.isInteger(n)) return "header";
    size += n;
  }
  if (size > (side === "request" ? 590481 : 4096)) return "header";
  if (side === "reply")
    return expected.reply.every((f) => map.get(f.key) === f.value) ? "accept" : "refuse";
  // Reconstruct from strict JSON and exact UTF-8. Re-encoding under the
  // fixture context checks canonical CBOR, roles, limits and commitments.
  const text = (key: string) =>
    new TextDecoder("utf8", { fatal: true }).decode(
      Buffer.from(map.get(`capsule.${key}`)?.slice(2) ?? "", "hex"),
    );
  try {
    const base = JSON.parse(proposal);
    base.source.files["main.mjs"] = text("source");
    base.input.value = JSON.parse(text("inline-input"));
    const rebuilt = encode(JSON.stringify(base));
    return rebuilt.request.every((f) => map.get(f.key) === f.value) ? "accept" : "refuse";
  } catch {
    return "refuse";
  }
}

test("RegisterPlanV1 exact dictionaries and independent reconstruction", () => {
  for (const [pair, raw] of [
    [vectors.a, proposal],
    [vectors.b, proposal.replace("return value;", "return 1 < 2;").replace("rocket:", "planet:")],
  ] as const) {
    const encoded = encode(raw);
    assert.deepEqual(encoded, pair);
    assert.equal(decode(pair.request, "request", encoded), "accept");
    assert.equal(decode(pair.reply, "reply", encoded), "accept");
  }
  for (const c of vectors.cases) {
    const outcome = decode(mutate(vectors.a[c.side], c.patch), c.side, vectors.a);
    assert.equal(outcome, c.expected === "shape" ? "refuse" : c.expected, c.name);
  }
  assert.throws(() => encode(proposal.replace("5000", "10001")));
});

test("RegisterPlanV1 delivery does not decide publication", () => {
  assert.deepEqual(vectors.refusal, fields({ ...common, status: "u:8", reason: "u:12" }));
  assert.equal(decode(vectors.refusal, "reply", vectors.a), "header");
  for (const f of vectors.flows) {
    const retained: Pair[] = [];
    const replies: string[] = [];
    for (let i = 0; i < (f.retry ? 2 : 1); i++) {
      if (f.cancel === "before" || (f.elapsed ?? 0) >= 5000) break;
      const call = encode(proposal, i + 1);
      assert.equal(decode(call.request, "request", call), "accept");
      const response = i === 0 ? vectors.a.reply : vectors.retry;
      assert.equal(decode(response, "reply", call), "accept");
      if (i === 1) assert.equal(decode(vectors.a.reply, "reply", call), "refuse");
      retained.push(call);
      if (f.cancel !== "after" && (!f.lost || i > 0)) replies.push(call.locator);
    }
    assert.equal(retained.length, f.commits, f.name);
    assert.equal(replies.length, f.delivered, f.name);
    if (f.retry) assert.deepEqual(replies, [data(Buffer.alloc(16, 52))]);
  }
});

test("RegisterPlanV1 shared capacity and held connections", () => {
  for (const c of vectors.capacity) {
    const fits = c.held + c.charge <= 2626696 && c.count + 1 <= 8 && c.service + 1 <= 4 && !c.busy;
    assert.equal(fits, c.accept, c.name);
  }
  assert.equal(2626696 - 4 * 590481, 264772);
  assert(8 * 590481 > 2626696);
});
