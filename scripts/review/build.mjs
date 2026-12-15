import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { mkdirSync, readFileSync, renameSync, writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";

const root = new URL("../../", import.meta.url);
const local = (path) => readFileSync(new URL(path, import.meta.url), "utf8");
const sha = (text) => createHash("sha256").update(text).digest("base64");

// Only these two reviewed public Go projections can produce the demo. Change
// the pin only with independent review of the new fixtures and disclosure.
export function renderBundle(raw) {
  if (
    createHash("sha256").update(raw).digest("hex") !==
    "3597b8776fc450c9924ce6bb30262010052bc3d5ab59d41e16b802a0b905ac79"
  ) {
    throw new Error("Unexpected offline projections");
  }
  return page(raw, false);
}

export function generateWalkthrough() {
  const run = (name, pkg, marker, input) => {
    const args = ["test", "-count=1", "-v", "-run", `^${name}$`, `./internal/execution/${pkg}`];
    if (!input) args.push("-args", "-offline-preview");
    const output = execFileSync("go", args, {
      cwd: root,
      encoding: "utf8",
      maxBuffer: 65536,
      timeout: 120000,
      env: { ...process.env, CAPSULE_TEST_WALKTHROUGH: input },
    });
    const records = output.split(/\r?\n/).filter((line) => line.startsWith(`${marker} `));
    if (records.length !== 1) throw new Error("Expected a single walkthrough record");
    const encoded = records[0].slice(marker.length + 1);
    if (!encoded || Buffer.from(encoded, "base64").toString("base64") !== encoded)
      throw new Error("Invalid walkthrough encoding");
    return encoded;
  };
  const pair = run("TestOfflineAttemptInput", "authorityplane", "OFFLINE_INPUT_V1");
  return renderWalkthrough(
    Buffer.from(
      run("TestOfflineWalkthrough", "registeredlifecycle", "OFFLINE_ATTEMPT_V2", pair),
      "base64",
    ),
  );
}

export function renderWalkthrough(raw) {
  if (
    createHash("sha256").update(raw).digest("hex") !==
    "7cc3d3062982dd49723b7359a36edd3bbfa4c74447e7cbebf6b7d3d7f1aa54e9"
  )
    throw new Error("Unexpected walkthrough");
  return page(raw, true);
}

function page(raw, walkthrough) {
  const app = local("app.mjs").replaceAll("\r\n", "\n");
  const style = local("review.css").replaceAll("\r\n", "\n");
  const script = walkthrough
    ? `${app}\nconst report=JSON.parse(atob("${raw.toString("base64")}"));\nmount(report.Views,report);\n`
    : `${app}\nmount(JSON.parse(atob("${raw.toString("base64")}")));\n`;
  return local("template.html")
    .replace(
      "<!--INSPECT-->",
      walkthrough
        ? '<button type="button" id="inspect" class="primary" hidden>Inspect outcome</button>'
        : "",
    )
    .replace("<!--TRACE-->", walkthrough ? local("trace.html") : "")
    .replace(
      "Offline approval review",
      walkthrough ? "Offline attempt walkthrough" : "Offline approval review",
    )
    .replace(
      "Explore what the Broker would show.",
      walkthrough
        ? "Simulate approval, then inspect a recorded result or refusal."
        : "Explore what the Broker would show.",
    )
    .replace("SCRIPT_HASH", sha(script))
    .replace("STYLE_HASH", sha(style))
    .replace("/*STYLE_CONTENT*/", () => style)
    .replace("/*SCRIPT_CONTENT*/", () => script);
}

export function generate() {
  const output = execFileSync(
    "go",
    [
      "test",
      "-count=1",
      "-v",
      "-run",
      "^TestOfflineReviewBundle$",
      "./internal/execution/authorityplane",
      "-args",
      "-offline-preview",
    ],
    { cwd: root, encoding: "utf8", maxBuffer: 65536, timeout: 120000 },
  );
  const records = [...output.matchAll(/^OFFLINE_REVIEW_V1 ([A-Za-z0-9+/=]+)\r?$/gm)];
  if (records.length !== 1) throw new Error("Expected a single complete review bundle");
  return renderBundle(Buffer.from(records[0][1], "base64"));
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const walkthrough = process.argv[2] === "--walkthrough";
  if (process.argv.length !== (walkthrough ? 3 : 2)) throw new Error("Unexpected arguments");
  const html = walkthrough ? generateWalkthrough() : generate();
  const dir = new URL("dist/", root);
  mkdirSync(dir, { recursive: true });
  const temp = new URL(`.review-${process.pid}.tmp`, dir);
  const file = new URL(walkthrough ? "offline-attempt.html" : "offline-review.html", dir);
  writeFileSync(temp, html, { flag: "wx" });
  renameSync(temp, file);
  console.log("Open the offline simulation locally", fileURLToPath(file));
}
