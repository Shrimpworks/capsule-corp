import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

import { CapsuleClient, prepareDraft } from "./index.js";

test("health accepts an ok daemon response", async () => {
  const client = new CapsuleClient({
    fetch: async () => Response.json({ status: "ok" }),
  });

  assert.equal(await client.health(), "ok");
});

test("health rejects a non-2xx daemon response", async () => {
  const client = new CapsuleClient({
    fetch: async () => new Response("", { status: 503, statusText: "Service Unavailable" }),
  });

  await assert.rejects(() => client.health(), /capsule daemon returned HTTP 503/);
});

test("health rejects an unexpected daemon response", async () => {
  const client = new CapsuleClient({
    fetch: async () => Response.json({ status: "degraded" }),
  });

  await assert.rejects(() => client.health(), /unexpected daemon health status/);
});

test("health rejects a malformed daemon response", async () => {
  const client = new CapsuleClient({
    fetch: async () => Response.json({ status: 42 }),
  });

  await assert.rejects(() => client.health(), /malformed health response/);
});

test("version accepts a well-formed daemon response", async () => {
  const client = new CapsuleClient({
    fetch: async () => Response.json({ version: "0.0.0", commit: "abc123", buildDate: "unknown" }),
  });

  assert.deepEqual(await client.version(), {
    version: "0.0.0",
    commit: "abc123",
    buildDate: "unknown",
  });
});

test("version rejects a malformed daemon response", async () => {
  const client = new CapsuleClient({
    fetch: async () => Response.json({ version: "0.0.0" }),
  });

  await assert.rejects(() => client.version(), /malformed version response/);
});

test("listRuntimes accepts a well-formed daemon response", async () => {
  const profile = { name: "bun-data@1", runtime: "bun", status: "draft", available: false };
  const client = new CapsuleClient({
    fetch: async () => Response.json({ profiles: [profile] }),
  });

  assert.deepEqual(await client.listRuntimes(), [profile]);
});

test("listRuntimes rejects a response with a malformed profile entry", async () => {
  const client = new CapsuleClient({
    fetch: async () =>
      Response.json({ profiles: [{ name: "bun-data@1", runtime: "unsupported-runtime" }] }),
  });

  await assert.rejects(() => client.listRuntimes(), /malformed runtimes response/);
});

test("listRuntimes rejects a response whose profiles field is not an array", async () => {
  const client = new CapsuleClient({
    fetch: async () => Response.json({ profiles: "not-an-array" }),
  });

  await assert.rejects(() => client.listRuntimes(), /malformed runtimes response/);
});

test("a baseUrl path prefix without a trailing slash is preserved, not dropped", async () => {
  let requestedUrl: string | undefined;
  const client = new CapsuleClient({
    baseUrl: "http://localhost:7777/v2",
    fetch: (input) => {
      requestedUrl = input.toString();
      return Promise.resolve(Response.json({ status: "ok" }));
    },
  });

  await client.health();

  assert.equal(requestedUrl, "http://localhost:7777/v2/healthz");
});

test("prepareDraft matches complete shared draft and refusal answers", () => {
  const cases = JSON.parse(
    readFileSync(
      new URL("../../../schemas/conformance/draft-projection-v0/cases.json", import.meta.url),
      "utf8",
    ),
  );
  for (const id of [
    "hello",
    "escaped-source",
    "canonical-input",
    "default-wall",
    "over-wall",
    "zero-wall",
    "source-over",
    "input-over",
  ]) {
    const row = cases.find((item: { id: string }) => item.id === id);
    const proposal = JSON.parse(Buffer.from(row.proposalBase64, "base64").toString());
    const { bytes, projection } = prepareDraft({
      source: proposal.source.files["main.mjs"],
      input: proposal.input.value,
      wallTimeMs: proposal.requestedLimits.wallTimeMs,
      outputMaxBytes: proposal.outputs[0].maxBytes,
    });
    delete proposal.labels;
    assert.deepEqual(JSON.parse(new TextDecoder().decode(bytes)), proposal, id);
    assert.deepEqual(projection, row.expected, id);
  }
});

test("prepareDraft has stable bytes and rejects lossy JSON", () => {
  const request = { source: "", outputMaxBytes: 123 };
  assert.deepEqual(
    prepareDraft({ ...request, input: { a: 1, b: 2 } }).bytes,
    prepareDraft({ ...request, input: { b: 2, a: 1 } }).bytes,
  );
  assert.throws(() => prepareDraft({ ...request, input: NaN }), TypeError);
});
