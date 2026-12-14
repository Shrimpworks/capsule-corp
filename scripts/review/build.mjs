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
  const app = local("app.mjs").replaceAll("\r\n", "\n");
  const style = local("review.css").replaceAll("\r\n", "\n");
  const script = `${app}\nmount(JSON.parse(atob("${raw.toString("base64")}")));\n`;
  return local("template.html")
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
  const html = generate();
  const dir = new URL("dist/", root);
  mkdirSync(dir, { recursive: true });
  const temp = new URL(`.review-${process.pid}.tmp`, dir);
  const file = new URL("offline-review.html", dir);
  writeFileSync(temp, html, { flag: "wx" });
  renameSync(temp, file);
  console.log("Open the offline simulation locally", fileURLToPath(file));
}
