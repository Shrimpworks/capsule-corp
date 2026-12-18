import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import {
  copyFileSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  symlinkSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";

const script = new URL("./native-app.sh", import.meta.url);

test("local viewer avoids signing, installation, registration and networking", () => {
  assert.doesNotMatch(
    readFileSync(script, "utf8"),
    /\b(codesign|install|installer|notarytool|lsregister|launchctl|curl|wget|ssh|git|nc)\b|\/Applications|https?:|\/dev\/tcp/i,
  );
});

test("viewer requires macOS and packages only the local Swift products and resources", (t) => {
  const root = mkdtempSync(join(tmpdir(), "viewer test "));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  const tools = join(root, "scripts");
  mkdirSync(tools);
  const local = join(tools, "native-app.sh");
  copyFileSync(script, local);
  for (const name of ["dirname", "mktemp", "mkdir", "cp", "cat"]) {
    symlinkSync(
      name === "dirname" || name === "mktemp" ? `/usr/bin/${name}` : `/bin/${name}`,
      join(tools, name),
    );
  }
  const stub = (name, body) =>
    writeFileSync(join(tools, name), `#!/bin/sh\nset -eu\n${body}\n`, { mode: 0o755 });
  stub("uname", 'echo "$SYSTEM"');
  const run = (SYSTEM) =>
    spawnSync("/bin/bash", [local], { encoding: "utf8", env: { PATH: tools, HOME: root, SYSTEM } });
  const refused = run("Linux");
  assert.equal(refused.status, 1);
  assert.match(refused.stderr, /requires macOS/);

  const bin = join(root, "native", ".build", "debug");
  mkdirSync(join(bin, "Example.bundle"), { recursive: true });
  writeFileSync(join(bin, "Example.bundle", "data"), "sample");
  writeFileSync(join(bin, "CapsuleApp"), "viewer", { mode: 0o755 });
  stub(
    "swift",
    `case "$*" in
    "build --product CapsuleApp --disable-automatic-resolution") echo built > .build/built ;;
    "build --product capsule --disable-automatic-resolution") printf cli > .build/debug/capsule ;;
    "build --show-bin-path --disable-automatic-resolution") test -f .build/built && echo "$PWD/.build/debug" ;;
    *) exit 1 ;;
  esac`,
  );
  stub("plutil", 'test "$1" = -lint && test -f "$2" && echo linted');
  const result = run("Darwin");
  assert.equal(result.status, 0, result.stderr);
  const [lint, app, open] = result.stdout.trim().split("\n");
  assert.equal(lint, "linted");
  assert.ok(app.startsWith(join(root, "native", ".build", "viewer.")));
  assert.ok(app.endsWith("/Capsule Draft Viewer.app"));
  assert.match(open, /^open .*Capsule\\ Draft\\ Viewer\.app$/);
  const read = (path) => readFileSync(join(app, "Contents", path), "utf8");
  assert.equal(read("MacOS/CapsuleApp"), "viewer");
  assert.equal(read("MacOS/capsule"), "cli");
  assert.equal(read("Resources/Example.bundle/data"), "sample");
  const plist = read("Info.plist");
  for (const [key, value] of Object.entries({
    CFBundleExecutable: "CapsuleApp",
    CFBundleIdentifier: "local.capsule.dev.draft-viewer",
    CFBundleName: "Capsule Draft Viewer",
    CFBundlePackageType: "APPL",
    LSMinimumSystemVersion: "14.0",
    NSPrincipalClass: "NSApplication",
  }))
    assert.ok(plist.includes(`<key>${key}</key><string>${value}</string>`), key);
  assert.match(plist, /<key>NSHighResolutionCapable<\/key><true\/>/);
});
