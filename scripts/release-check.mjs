import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import path from "node:path";
import SwaggerParser from "@apidevtools/swagger-parser";

const root = path.resolve(import.meta.dirname, "..");
const openapiPath = path.join(root, "specification/v0.1/openapi/openapi.yaml");
const api = await SwaggerParser.parse(openapiPath);
const headerVersion = api.components.parameters.ProtocolVersion.schema.const;
assert.equal(headerVersion, `v${api.info.version}`, "OpenAPI version and protocol header must match");
assert.match(headerVersion, /^v(?:0|[1-9]\d*)\.(?:0|[1-9]\d*)\.(?:0|[1-9]\d*)$/);

const changelog = await readFile(path.join(root, "CHANGELOG.md"), "utf8");
assert.match(changelog, /^## Unreleased\s*$/m, "CHANGELOG must retain an Unreleased section");
assert.match(changelog, new RegExp("^## " + api.info.version.replaceAll(".", "\\.") + " — \\d{4}-\\d{2}-\\d{2}$", "m"), "published protocol version needs a dated changelog entry");
const tsPackage = JSON.parse(await readFile(path.join(root, "sdk/typescript/package.json"), "utf8"));
assert.equal(tsPackage.version, api.info.version, "TypeScript SDK version must match protocol release");
const pyPackage = await readFile(path.join(root, "sdk/python/pyproject.toml"), "utf8");
assert.match(pyPackage, new RegExp('^version = "' + api.info.version.replaceAll(".", "\\.") + '"$', "m"), "Python SDK version must match protocol release");
const policy = await readFile(path.join(root, "specification/versioning.md"), "utf8");
for (const phrase of ["MAJOR", "MINOR", "PATCH", "unsupported_version", "OMGP-Version"]) {
  assert.ok(policy.includes(phrase), `versioning policy is missing ${phrase}`);
}

console.log(`release metadata consistent for ${headerVersion}`);
