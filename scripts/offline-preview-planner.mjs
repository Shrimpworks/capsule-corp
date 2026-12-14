// Test child of the Go submission core. Only the parent's bounded fixture pipe
// carries application bytes. This process never evaluates the submitted source.
import {
  constructExecutionPlan,
  createTrustedExecutionPlanBindings,
  createTrustedExecutionPlanDigest,
  createTrustedExecutionPlanInstallationId,
  createTrustedProfileRegistryContext,
  createTrustedUserPolicyContext,
  decodeJobProposal,
  resolveJobProposal,
} from "../packages/protocol/dist/index.js";

function digest(value, role) {
  return createTrustedExecutionPlanDigest(new Uint8Array(32).fill(value), role);
}

// Fixed public context from the ordinary plan conformance vector.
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

function plan(bytes) {
  const decoded = decodeJobProposal(bytes);
  if (!decoded.ok) return { refusal: "decode" };
  const resolution = resolveJobProposal(
    decoded.proposal,
    createTrustedProfileRegistryContext([
      {
        alias: "fixture-active@1",
        status: "active",
        exactWallTimeMs: { minimum: 1, maximum: 10_000 },
      },
    ]),
    createTrustedUserPolicyContext({ wallTimeMs: { trustedDefault: 5_000, ceiling: 10_000 } }),
  );
  if (!resolution.ok) return { refusal: "resolve" };
  const { source, planInputs, inlineInput } = resolution.resolved;
  const result = constructExecutionPlan(planInputs, bindings);
  if (!result.ok) return { refusal: "construct" };
  return {
    ...(process.argv[2] === "--custody-v1"
      ? { input: Buffer.from(inlineInput.exactBytes.bytes).toString("base64") }
      : {}),
    inlineDigest: Buffer.from(planInputs.inlineInputDigest, "hex").toString("base64"),
    plan: Buffer.from(result.plan.copyExactBytes()).toString("base64"),
    manifest: Buffer.from(source.manifest.exactBytes.bytes).toString("base64"),
    source: Buffer.from(source.files[0].utf8Bytes.bytes).toString("base64"),
  };
}

const chunks = [];
let size = 0;
for await (const chunk of process.stdin) {
  size += chunk.length;
  if (size > 2_097_152) throw new Error("fixture exceeds proposal limit");
  chunks.push(chunk);
}
process.stdout.write(JSON.stringify(plan(new Uint8Array(Buffer.concat(chunks)))));
