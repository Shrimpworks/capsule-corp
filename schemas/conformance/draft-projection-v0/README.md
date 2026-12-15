# Local draft known answers v0

Read cases.json as a UTF-8 array. Each object has exactly three fields.

- `id` is a unique case name.
- `proposalBase64` is standard padded Base64 of the complete proposal bytes.
  Swift tests should pass `Data(base64Encoded:)` output directly to the core.
  Preserve empty data, malformed UTF-8, whitespace and duplicate keys.
- `expected` is the complete result. Compare structurally, including exact
  keys and array order. Compare strings by UTF-8 bytes without normalization.

Both variants have `version` equal to `capsule.draft-projection/v0`.
For `kind` equal to `refusal`, only `classification` and `code` follow.
Use the first refusal from strict JobProposal decoding then resolution.
Empty means zero proposal bytes. Never echo rejected content.

For `kind` equal to `draft`, see the first case, `hello`, for all keys.
Show `status` (Unregistered draft) and `unavailableReason`. Keep all
registration, approval, signing and launch controls unavailable.

- `source` commits to the exact UTF-8 bytes of the decoded main.mjs string.
  Display uses ADR-0043 bytewise ASCII escaping. Escape backslash, LF, CR
  and tab as `\\`, `\n`, `\r` and `\t`. Keep other printable ASCII except
  <, >, &, both quotes and backtick. Encode remaining bytes as lowercase
  `\xhh`. Render as plain text.
- `input` commits to the resolver's canonical inline JSON value alone.
  Both commitments give byteLength and lowercase hex sha256 before display
  escaping. Each allows at most 262144 bytes.
- `requestedCapabilities` names only the inline JSON slots. The local
  `runtimeProfile` alias bun-data@1 implies no installed runtime or grant.
  `limits` preserves output maxBytes and wallTimeMs (1 through 10000,
  default 5000). wallTimeOrigin distinguishes requested and trusted-default.
  These fixed preview values have no authority over installed policy.

Build with `pnpm --filter @capsule-corp/protocol build`, then run
`node scripts/generate-draft-projection-fixtures.mjs` to regenerate or
append `--check` to compare bytes. Review changes before accepting them.
