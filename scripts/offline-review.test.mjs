import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import test from "node:test";
import { reviewSession } from "./review/app.mjs";
import { generate, renderBundle } from "./review/build.mjs";

const fixture = {
  ApprovalEligible: false,
  Expiry: { EffectiveNow: 10, PlanExpiresAt: 310, RegistrationExpiresAt: 311 },
};

test("practice outcomes require start, bind one session and remain terminal", () => {
  for (const [action, expected] of [
    ["approve", "approve"],
    ["decline", "decline"],
    ["cancel", "cancel"],
    ["expire", "expired"],
  ]) {
    const session = reviewSession(fixture, () => 1);
    const other = reviewSession(fixture, () => 1);
    assert.equal(session(action).status, "ready");
    assert.equal(session("start").remaining, 300000);
    assert.equal(session("unexpected").status, "pending");
    assert.equal(session(action).status, expected);
    for (const next of ["start", "approve", "decline", "cancel", "expire", "tick"])
      assert.equal(session(next).status, expected);
    assert.equal(other("tick").status, "ready");
  }
});

test("earlier deadline wins even without a timer callback, clock regression closes", () => {
  for (const registration of [309, 310, 311]) {
    const view = { ...fixture, Expiry: { ...fixture.Expiry, RegistrationExpiresAt: registration } };
    for (const offset of [-1, 0, 1]) {
      let now = 42;
      const session = reviewSession(view, () => now);
      session("start");
      now += (Math.min(registration, 310) - 10) * 1000 + offset;
      assert.equal(session("approve").status, offset < 0 ? "approve" : "expired");
    }
  }
  for (const invalid of [40, Number.NaN, Infinity]) {
    let now = 41;
    const session = reviewSession(fixture, () => now);
    session("start");
    now = 42;
    session("tick");
    now = invalid;
    assert.equal(session("approve").status, "expired");
  }
  assert.throws(() => reviewSession({ ...fixture, ApprovalEligible: true }, Date.now));
  assert.throws(() =>
    reviewSession({ ...fixture, Expiry: { ...fixture.Expiry, EffectiveNow: 310 } }, Date.now),
  );
});

test("offline page binds exact ineligible records and blocks misleading substitutions", () => {
  const html = generate();
  const encoded = html.match(/mount\(JSON\.parse\(atob\("([\w+/=]+)"\)/)?.[1];
  assert.ok(encoded);
  const bytes = Buffer.from(encoded, "base64");
  assert.equal(renderBundle(bytes), html);
  const views = JSON.parse(bytes);
  assert.equal(views.length, 2);
  const [first, second] = views;
  assert.notEqual(first.RegistrationIDHex, second.RegistrationIDHex);
  assert.notEqual(first.PlanDigestHex, second.PlanDigestHex);
  assert.notEqual(first.InlineJSON.DigestHex, second.InlineJSON.DigestHex);
  assert.match(second.Source.EscapedExactContent, /\\x3c/);
  for (const view of views) {
    assert.equal(view.ApprovalEligible, false);
    assert.equal(view.InlineJSON.ContentBytesShown, false);
    assert.equal(view.Interaction.InstalledUIEvidence, false);
    assert.equal(view.Warnings.length, 6);
    assert.equal(view.Source.ByteLength, 50);
    assert.equal(view.Limits.WallTimeMS, 5000);
  }
  for (const mutate of [
    (v) => {
      v.RegistrationIDHex = second.RegistrationIDHex;
    },
    (v) => {
      v.Source.EscapedExactContent = "</script>\u202eApproved";
    },
    (v) => {
      v.Warnings = [];
    },
    (v) => {
      v.ApprovalEligible = true;
    },
    (v) => {
      v.Limits.WallTimeMS++;
    },
    (v) => {
      v.InlineJSON = second.InlineJSON;
    },
  ]) {
    const changed = structuredClone(views);
    mutate(changed[0]);
    assert.throws(() => renderBundle(Buffer.from(JSON.stringify(changed))), /Unexpected/);
  }
  assert.throws(() => renderBundle(bytes.subarray(1)));
  assert.match(html, /default-src 'none'/);
  assert.doesNotMatch(
    html,
    /\b(?:src|href|action)=|\.innerHTML|\beval\(|\bfetch\(|localStorage|sessionStorage/i,
  );
  for (const name of ["script", "style"]) {
    const content = html.split(new RegExp(`<${name}[^>]*>`))[1].split(`</${name}>`)[0];
    const hash = createHash("sha256").update(content).digest("base64");
    assert.ok(html.includes(`${name}-src 'sha256-${hash}'`));
  }
});
