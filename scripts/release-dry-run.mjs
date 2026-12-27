import { randomUUID } from "node:crypto";
import { execFileSync } from "node:child_process";
import path from "node:path";

const root = path.resolve(import.meta.dirname, "..");
const tag = `omgp-dry-run-${Date.now()}-${randomUUID().slice(0, 8)}`;
let created = false;

function git(...args) {
  return execFileSync("git", args, { cwd: root, encoding: "utf8", stdio: ["ignore", "pipe", "pipe"] }).trim();
}

try {
  execFileSync("npm", ["run", "release:check"], { cwd: root, stdio: "inherit" });
  git("tag", "-a", tag, "-m", "Local OMGP release rehearsal");
  created = true;
  const type = git("cat-file", "-t", `refs/tags/${tag}`);
  if (type !== "tag") throw new Error(`expected annotated tag object, got ${type}`);
  const target = git("rev-parse", `refs/tags/${tag}^{commit}`);
  const head = git("rev-parse", "HEAD");
  if (target !== head) throw new Error("rehearsal tag does not point at HEAD");
  console.log(`annotated local tag rehearsal passed: ${tag}`);
} finally {
  if (created) {
    git("tag", "-d", tag);
    console.log(`temporary local tag removed: ${tag}`);
  }
}
