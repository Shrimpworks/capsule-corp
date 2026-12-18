import { projectDraft } from "@capsule-corp/protocol";

type Json = null | boolean | number | string | readonly Json[] | { readonly [key: string]: Json };

/** One main.mjs source string, plain JSON input and requested local preview limits. */
export interface DraftRequest {
  readonly source: string;
  readonly input: Json;
  readonly wallTimeMs?: number;
  readonly outputMaxBytes: number;
}

// Stable key order. Never let stringify silently drop a field or turn NaN into null.
function ordered(_key: string, value: unknown): unknown {
  if (typeof value === "number" && (!Number.isFinite(value) || Object.is(value, -0))) {
    throw new TypeError("Use finite JSON numbers without negative zero.");
  }
  if (value === null || Array.isArray(value)) return value;
  if (typeof value === "object") {
    return Object.fromEntries(
      Object.entries(value).sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0)),
    );
  }
  if (["number", "string", "boolean"].includes(typeof value)) return value;
  throw new TypeError("Expected a JSON value.");
}

/** Prepare a local preview from plain JSON data. No daemon or file access. */
export function prepareDraft({ source, input, wallTimeMs, outputMaxBytes }: DraftRequest) {
  const proposal = {
    apiVersion: "capsule.dev/v0",
    kind: "JobProposal",
    source: { entrypoint: "main.mjs", files: { "main.mjs": source } },
    runtimeProfile: "bun-data@1",
    input: { slot: "primary-data", kind: "inline-json", value: input },
    requestedLimits: wallTimeMs === undefined ? {} : { wallTimeMs },
    outputs: [{ slot: "transformed-json", kind: "inline-json", maxBytes: outputMaxBytes }],
  };
  const bytes = new TextEncoder().encode(JSON.stringify(proposal, ordered));
  return { bytes, projection: projectDraft(bytes) };
}
