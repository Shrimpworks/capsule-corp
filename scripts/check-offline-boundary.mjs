import { execFileSync } from "node:child_process";

// Scope the guard to the current Go command graph. Future product wiring
// needs explicit review before admitting a dependency on the fake actor.
const packages = execFileSync("go", ["list", "-deps", "./cmd/..."], { encoding: "utf8" })
  .trim()
  .split(/\r?\n/);
if (!packages.some((name) => name === "capsule.local/capsule/cmd/capsuled")) {
  throw new Error("missing daemon build graph");
}
if (packages.includes("capsule.local/capsule/internal/execution/registeredlifecycle")) {
  throw new Error("unexpected simulated backend in command graph");
}
