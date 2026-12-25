import assert from "node:assert/strict";
import { access, readFile, readdir } from "node:fs/promises";
import path from "node:path";
import test from "node:test";
import SwaggerParser from "@apidevtools/swagger-parser";
import Ajv2020 from "ajv/dist/2020.js";
import addFormats from "ajv-formats";

const root = path.resolve(import.meta.dirname, "..");
const specRoot = path.join(root, "specification", "v0.1");
const openapiPath = path.join(specRoot, "openapi", "openapi.yaml");
const sharedPath = path.join(specRoot, "openapi", "schemas", "resources.schema.json");

async function filesBelow(directory) {
  const entries = await readdir(directory, { withFileTypes: true });
  const nested = await Promise.all(entries.map(async (entry) => {
    if (entry.isDirectory() && [".git", "node_modules"].includes(entry.name)) return [];
    const full = path.join(directory, entry.name);
    return entry.isDirectory() ? filesBelow(full) : [full];
  }));
  return nested.flat();
}

async function jsonFile(filePath) {
  return JSON.parse(await readFile(filePath, "utf8"));
}

function pointerValue(document, pointer) {
  let value = document;
  for (const token of pointer.replace(/^\//, "").split("/").filter(Boolean)) {
    const key = token.replace(/~1/g, "/").replace(/~0/g, "~");
    assert.ok(value !== null && typeof value === "object" && key in value, `missing JSON Pointer segment ${key}`);
    value = value[key];
  }
  return value;
}

function projectedRequest(example) {
  return {
    input: example.input,
    ...(example.parameters === undefined ? {} : { parameters: example.parameters }),
  };
}

function assertCapabilitySemantics(capability) {
  for (const operation of capability.operations) {
    const expectedPrimaryType = operation.operation.startsWith("image.")
      ? "image"
      : operation.operation.startsWith("video.") ? "video" : "audio";
    const roles = operation.output_roles;
    assert.equal(new Set(roles.map((item) => item.role)).size, roles.length, `${operation.operation} output roles are unique`);
    for (const item of roles) {
      assert.ok(Number.isInteger(item.min_per_item) && Number.isInteger(item.max_per_item));
      assert.ok(0 <= item.min_per_item && item.min_per_item <= item.max_per_item && item.max_per_item >= 1,
        `${operation.operation}/${item.role} requires 0 <= min_per_item <= max_per_item and max_per_item >= 1`);
    }
    const primary = roles.filter((item) => item.role === "primary");
    assert.equal(primary.length, 1, `${operation.operation} declares one primary role`);
    assert.equal(primary[0].type, expectedPrimaryType);
    assert.equal(primary[0].min_per_item, 1);
    assert.equal(primary[0].max_per_item, 1);
  }
}

const operationCases = [
  ["image-generate", "images/generate.json", "image-generate.json"],
  ["image-edit", "images/edit.json", "image-edit.json"],
  ["video-generate", "videos/generate.json", "video-generate.json"],
  ["video-edit", "videos/edit.json", "video-edit.json"],
  ["music-generate", "audio/music.json", "music-generate.json"],
  ["speech-synthesize", "audio/speech.json", "speech-synthesize.json"],
  ["audio-generate", "audio/sound-effect.json", "audio-generate.json"],
];

test("OpenAPI 3.1 parses and every OpenAPI reference resolves", async () => {
  const api = await SwaggerParser.parse(openapiPath);
  assert.equal(api.openapi, "3.1.0");
  assert.equal(api.info.version, "0.1.0-draft");
  assert.equal(api.components.parameters.ProtocolVersion.schema.const, `v${api.info.version}`);
  assert.ok(api.paths["/v1/generations"].post);
  assert.ok(api.paths["/v1/generations/by-key"].get);
  assert.ok(api.paths["/v1/assets/{id}/content"].get);

  const operations = new Set();
  for (const pathItem of Object.values(api.paths)) {
    for (const [method, operation] of Object.entries(pathItem)) {
      if (!["get", "post", "put", "patch", "delete", "options", "head", "trace"].includes(method)) continue;
      assert.ok(operation.operationId, `${method.toUpperCase()} operation needs operationId`);
      assert.equal(operations.has(operation.operationId), false, `duplicate operationId ${operation.operationId}`);
      operations.add(operation.operationId);
      assert.ok(operation.responses && Object.keys(operation.responses).length, `${operation.operationId} needs responses`);
    }
  }
  assert.ok(operations.size >= 10);

  async function visit(value, context = "") {
    if (!value || typeof value !== "object") return;
    if (context === "request_schema" || context === "value") return;
    if (typeof value.$ref === "string") {
      const [fileName, fragment] = value.$ref.split("#", 2);
      if (!fileName) {
        pointerValue(api, fragment ?? "");
      } else {
        const targetPath = path.resolve(path.dirname(openapiPath), fileName);
        await access(targetPath);
        const target = targetPath.endsWith(".yaml") || targetPath.endsWith(".yml")
          ? await SwaggerParser.parse(targetPath)
          : await jsonFile(targetPath);
        if (fragment) pointerValue(target, fragment);
      }
    }
    for (const [key, nested] of Object.entries(value)) await visit(nested, key);
  }
  await visit(api);
});

test("every JSON file parses and all declared schemas compile in strict mode", async () => {
  const jsonPaths = (await filesBelow(specRoot)).filter((file) => file.endsWith(".json"));
  assert.ok(jsonPaths.length >= 27);
  const documents = await Promise.all(jsonPaths.map(async (file) => [file, await jsonFile(file)]));
  const ajv = new Ajv2020({ allErrors: true, strict: true, strictRequired: false });
  addFormats(ajv);

  const shared = documents.find(([file]) => file === sharedPath)?.[1] ?? await jsonFile(sharedPath);
  const validators = new Map();
  validators.set("shared", ajv.compile(shared));
  for (const [name] of operationCases) {
    const schemaPath = path.join(specRoot, "openapi", "media", `${name}.schema.json`);
    validators.set(name, ajv.compile(await jsonFile(schemaPath)));
  }
  assert.equal(validators.size, 8);
});

test("seven valid operation examples pass their operation schemas", async () => {
  const ajv = new Ajv2020({ allErrors: true, strict: true, strictRequired: false });
  addFormats(ajv);
  for (const [name, positivePath] of operationCases) {
    const schema = await jsonFile(path.join(specRoot, "openapi", "media", `${name}.schema.json`));
    const validate = ajv.compile(schema);
    const example = await jsonFile(path.join(specRoot, "examples", positivePath));
    assert.equal(validate(projectedRequest(example.value)), true, `${positivePath}: ${JSON.stringify(validate.errors)}`);
  }
});

test("seven rejected operation examples fail their operation schemas", async () => {
  const ajv = new Ajv2020({ allErrors: true, strict: true, strictRequired: false });
  addFormats(ajv);
  for (const [name, , negativeName] of operationCases) {
    const schema = await jsonFile(path.join(specRoot, "openapi", "media", `${name}.schema.json`));
    const validate = ajv.compile(schema);
    const example = await jsonFile(path.join(specRoot, "examples", "rejected", negativeName));
    assert.equal(validate(projectedRequest(example.value)), false, `${negativeName} unexpectedly passed`);
  }
});

test("terminal examples and capability declarations match shared resource schemas", async () => {
  const ajv = new Ajv2020({ allErrors: true, strict: true, strictRequired: false });
  addFormats(ajv);
  const shared = await jsonFile(sharedPath);
  ajv.addSchema(shared);
  const validateGeneration = ajv.compile({ $ref: `${shared.$id}#/$defs/Generation` });
  const validateCapabilities = ajv.compile({ $ref: `${shared.$id}#/$defs/Capabilities` });
  for (const name of ["accepted.json", "partial-image-batch.json", "mixed-video-files.json"]) {
    const example = await jsonFile(path.join(specRoot, "examples", "generations", name));
    assert.equal(validateGeneration(example.value), true, `${name}: ${JSON.stringify(validateGeneration.errors)}`);
  }
  const capability = await jsonFile(path.join(specRoot, "examples", "capabilities", "video-model.json"));
  assert.equal(validateCapabilities(capability.value), true, JSON.stringify(validateCapabilities.errors));
  assertCapabilitySemantics(capability.value);
});

test("webhook secrets are allowed exactly once on create and rotation responses", async () => {
  const ajv = new Ajv2020({ allErrors: true, strict: true });
  addFormats(ajv);
  const shared = await jsonFile(sharedPath);
  const read = ajv.compile(shared.$defs.WebhookDestination);
  const write = ajv.compile(shared.$defs.WebhookDestinationWithSecret);
  const metadata = {
    id: "whd_example",
    url: "https://callbacks.example.com/omgp",
    status: "pending",
    created_at: "2026-12-23T17:10:00Z",
  };
  const once = { ...metadata, secret: "whsec_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA" };
  assert.equal(read(metadata), true);
  assert.equal(read(once), false, "read responses must never expose a secret");
  assert.equal(write(once), true, "create and rotation return the secret once");
  assert.equal(write(metadata), false, "create and rotation require the new secret");
  assert.equal(write({ ...once, credential: "unexpected" }), false, "response stays closed");
  const api = await SwaggerParser.parse(openapiPath);
  for (const [route, code] of [
    ["/v1/webhook-destinations", "201"],
    ["/v1/webhook-destinations/{id}/rotate-secret", "200"],
  ]) {
    const ref = api.paths[route].post.responses[code].content["application/json"].schema.$ref;
    assert.match(ref, /#\/\$defs\/WebhookDestinationWithSecret$/);
  }
  const verification = api.paths["/v1/webhook-destinations/{id}/verify"].post;
  assert.equal(verification.requestBody, undefined, "verification only uses the stored one-time secret");
  const verifiedRef = verification.responses["200"].content["application/json"].schema.$ref;
  assert.match(verifiedRef, /#\/\$defs\/WebhookDestination$/);
  const rotation = api.paths["/v1/webhook-destinations/{id}/rotate-secret"].post;
  const rotationPath = api.paths["/v1/webhook-destinations/{id}/rotate-secret"];
  const rotationParameters = [...(rotationPath.parameters ?? []), ...(rotation.parameters ?? [])];
  assert.ok(rotationParameters.some((parameter) => parameter.$ref === "#/components/parameters/IdempotencyKey" || (parameter.name === "Idempotency-Key" && parameter.in === "header")), "rotation retries must recover the same secret");
});

test("deliberately incompatible controls are rejected by the shared schema", async () => {
  const ajv = new Ajv2020({ allErrors: true, strict: true });
  addFormats(ajv);
  const shared = await jsonFile(sharedPath);
  ajv.addSchema(shared);
  const validateGeneration = ajv.compile({ $ref: `${shared.$id}#/$defs/Generation` });
  const invalidGeneration = await jsonFile(path.join(root, "test", "fixtures", "incompatible-generation.json"));
  assert.equal(validateGeneration(invalidGeneration), false, "wrong usage unit should be rejected");
  const validateCapabilities = ajv.compile({ $ref: `${shared.$id}#/$defs/Capabilities` });
  const invalidCapabilities = await jsonFile(path.join(root, "test", "fixtures", "incompatible-capability.json"));
  assert.equal(validateCapabilities(invalidCapabilities), false, "primary output bounds should be rejected");
  const invalidPrimaryType = await jsonFile(path.join(root, "test", "fixtures", "incompatible-primary-type.json"));
  assert.equal(validateCapabilities(invalidPrimaryType), false, "wrong primary output type should be rejected");
  const invalidRoleBounds = await jsonFile(path.join(root, "test", "fixtures", "incompatible-role-bounds.json"));
  assert.equal(validateCapabilities(invalidRoleBounds), true, "JSON Schema cannot compare two instance values directly");
  assert.throws(() => assertCapabilitySemantics(invalidRoleBounds), /min_per_item/);
});

test("both README walkthroughs keep the same parseable examples", async () => {
  const readmes = await Promise.all(["README.md", "README.zh-CN.md"].map((name) => readFile(path.join(root, name), "utf8")));
  const extract = (content) => [...content.matchAll(/```(sh|json)\n([\s\S]*?)\n```/g)].map((match) => [match[1], match[2]]);
  const [english, chinese] = readmes.map(extract);
  assert.ok(english.length > 0);
  assert.deepEqual(chinese, english);
  for (const [language, body] of english) {
    if (language === "json") JSON.parse(body);
    if (language === "sh" && body.includes("--data '") && body.includes("curl")) {
      JSON.parse(body.split("--data '")[1].split("'", 1)[0]);
    }
  }
});

test("repository-local Markdown links, anchors and fenced blocks resolve", async () => {
  const markdownPaths = (await filesBelow(root)).filter((file) => file.endsWith(".md"));
  assert.ok(markdownPaths.length >= 39);
  for (const filePath of markdownPaths) {
    const content = await readFile(filePath, "utf8");
    assert.doesNotMatch(content, /[\t ]+$/m, `${path.relative(root, filePath)} has trailing whitespace`);
    const fenceCount = [...content.matchAll(/^\s*```/gm)].length;
    assert.equal(fenceCount % 2, 0, `${path.relative(root, filePath)} has an unclosed code fence`);
    for (const match of content.matchAll(/\[[^\]]*\]\(([^)]+)\)/g)) {
      const raw = match[1].trim().split(/\s+/, 1)[0].replace(/^<|>$/g, "");
      if (!raw || /^(?:https?:|mailto:|#)/i.test(raw)) continue;
      const [relativeTarget, anchor] = raw.split("#", 2);
      const targetPath = path.resolve(path.dirname(filePath), decodeURIComponent(relativeTarget || path.basename(filePath)));
      await access(targetPath);
      if (!anchor) continue;
      const targetText = await readFile(targetPath, "utf8");
      const anchors = [...targetText.matchAll(/^#{1,6}\s+(.+?)\s*#*$/gm)].map((heading) => heading[1]
        .toLowerCase()
        .replace(/<[^>]*>/g, "")
        .replace(/[`*_]/g, "")
        .replace(/[^\p{L}\p{N} -]/gu, "")
        .trim()
        .replace(/\s+/g, "-"));
      assert.ok(anchors.includes(decodeURIComponent(anchor).toLowerCase()), `${path.relative(root, filePath)} links to missing anchor ${raw}`);
    }
  }
});

test("Webhook delivery management exposes only metadata and queues one empty POST", async () => {
  const api = await SwaggerParser.parse(openapiPath);
  const base = "/v1/webhook-destinations/{id}/deliveries";
  const event = base + "/{event_id}";
  assert.ok(api.paths[base].get.responses["200"]);
  assert.ok(api.paths[event].get.responses["200"]);
  const retry = api.paths[event + "/redeliver"].post;
  assert.ok(retry.responses["202"]);
  assert.equal(retry.requestBody, undefined);
  const doc = await jsonFile(sharedPath);
  const ajv = new Ajv2020({strict: true, strictRequired: false});
  addFormats(ajv);
  ajv.addSchema(doc);
  const valid = ajv.getSchema(doc.$id + "#/$defs/WebhookDeliveryPage");
  const now = "2026-12-25T10:30:00Z";
  const item = {id:"evt_1", destination_id:"whd_1", attempts:0, next_at:now, created_at:now, updated_at:now};
  const page = {data:[item], next_cursor:null};
  assert.equal(valid(page), true);
  assert.equal(valid({...page, next_cursor:"evt_1"}), true);
  assert.equal(valid({...page, next_cursor:"wrong"}), false);
  for (const invalid of [{secret:"private"}, {url:"https://example.org"}, {body:"private"}, {attempts:-1}, {last_status:700}])
    assert.equal(valid({...page, data:[{...item, ...invalid}]}), false);
});
