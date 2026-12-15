# ADR-0052: Share the native draft core

- Status: Accepted
- Date: 2026-12-14

## Context

The owner needs the macOS app and future CLI to agree on exactly what a
local proposal requests, including byte limits and refusal reasons.
[ADR-0044](0044-select-private-xpc-internal-alpha-cli-adapter.md) also
anticipates a separately identifiable signed CLI for a future installed adapter.

## Decision

Use one SwiftPM package at `native/`. Its SwiftUI macOS app target and later
`capsule` executable target share the `CapsuleDraftCore` library for decoding,
validation and projection. A native executable can eventually carry its own
code signing identity. Sharing a library grants neither target authority.

The TypeScript protocol package is the oracle. Test the Swift core against
the same [known answers](../../schemas/conformance/draft-projection-v0/README.md)
as TypeScript, using exact proposal bytes and complete results. Keep Node
and fixture generators out of the native runtime.

## Consequences

Both interfaces must show **Unregistered draft** and explain why registration,
approval, signing and launch are unavailable. A draft has no registration ID.
Only the bytewise display encoding carries over from ADR-0043. Trusted Broker
review still requires Supervisor readback. ADR-0040 remains in force.

Maintaining Swift and TypeScript requires reviewing vector changes together
and testing both consumers before claiming parity. Revisit the package split
if installed identity or isolation requirements conflict with shared code.
Installed actions remain `BLOCKED`.
