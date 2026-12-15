import { decodeJobProposal, type JobProposalDecodeRefusal } from "./job-proposal-decoder.js";
import {
  createTrustedProfileRegistryContext,
  createTrustedUserPolicyContext,
  type JobProposalResolutionRefusal,
  resolveJobProposal,
} from "./job-proposal-resolver.js";

const version = "capsule.draft-projection/v0";
// A private resolution context for deterministic display only. Never expose
// the registry, retained candidate, or plan inputs to a draft consumer.
const registry = createTrustedProfileRegistryContext([
  { alias: "bun-data@1", status: "active", exactWallTimeMs: { minimum: 1, maximum: 10_000 } },
]);
const policy = createTrustedUserPolicyContext({
  wallTimeMs: { trustedDefault: 5_000, ceiling: 10_000 },
});

function refusal({
  classification,
  code,
}: JobProposalDecodeRefusal | JobProposalResolutionRefusal) {
  return { version, kind: "refusal", classification, code } as const;
}

// ADR-0043 bytewise ASCII escape. Never decode, normalize or truncate for display.
function escapeByte(byte: number): string {
  switch (byte) {
    case 92:
      return "\\\\";
    case 10:
      return "\\n";
    case 13:
      return "\\r";
    case 9:
      return "\\t";
  }
  const char = String.fromCharCode(byte);
  return byte >= 32 && byte <= 126 && !"<>&\"'`".includes(char)
    ? char
    : `\\x${byte.toString(16).padStart(2, "0")}`;
}

/** Project exact public proposal bytes for local inspection without registering or executing. */
export function projectDraft(bytes: Uint8Array) {
  const decoded = decodeJobProposal(bytes);
  if (!decoded.ok) return refusal(decoded.refusal);
  const result = resolveJobProposal(decoded.proposal, registry, policy);
  if (!result.ok) return refusal(result.refusal);

  const { source, inlineInput, runtimeProfile, output, wallTime } = result.resolved;
  const [file] = source.files;
  if (!file) throw new Error("Resolved proposal is missing main.mjs");
  return {
    version,
    kind: "draft",
    status: "Unregistered draft",
    runtimeProfile: runtimeProfile.alias,
    source: {
      entrypoint: source.entrypoint,
      display: file.utf8Bytes.bytes.map(escapeByte).join(""),
      byteLength: file.utf8Bytes.byteLength,
      sha256: file.contentDigest,
    },
    input: { byteLength: inlineInput.exactBytes.byteLength, sha256: inlineInput.digest },
    requestedCapabilities: { inlineJsonInput: inlineInput.slot, inlineJsonOutput: output.slot },
    limits: {
      wallTimeMs: wallTime.milliseconds,
      wallTimeOrigin: wallTime.origin,
      outputMaxBytes: output.maxJsonBytes,
    },
    unavailableReason:
      "Registration, approval, signing and launch are unavailable for local drafts.",
  } as const;
}
