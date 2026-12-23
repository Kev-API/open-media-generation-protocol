import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { createServer } from "node:net";
import path from "node:path";
import test, { after, before } from "node:test";
import Ajv2020 from "ajv/dist/2020.js";
import addFormats from "ajv-formats";
import { readFile } from "node:fs/promises";

const root = path.resolve(import.meta.dirname, "..");
const protocolVersion = "v0.1.0-draft";
const configuredBaseUrl = process.env.OMGP_COMPAT_BASE_URL;
const token = process.env.OMGP_TEST_TOKEN ?? "local-dev";
const modelImage = process.env.OMGP_MODEL_IMAGE ?? "demo-image";
const modelImageEdit = process.env.OMGP_MODEL_IMAGE_EDIT ?? "demo-image-edit";
const modelVideo = process.env.OMGP_MODEL_VIDEO ?? "demo-video";
const modelAudio = process.env.OMGP_MODEL_AUDIO ?? "demo-sound";
const ajv = new Ajv2020({ allErrors: true, strict: true });
addFormats(ajv);
ajv.addSchema(JSON.parse(await readFile(path.join(root, "specification/v0.1/openapi/schemas/resources.schema.json"), "utf8")));
const validateGeneration = ajv.compile({ $ref: "https://schemas.omgp.dev/v0.1/resources.schema.json#/$defs/Generation" });
const validateProblem = ajv.compile({ $ref: "https://schemas.omgp.dev/v0.1/resources.schema.json#/$defs/ProblemDetail" });
const validateAsset = ajv.compile({ $ref: "https://schemas.omgp.dev/v0.1/resources.schema.json#/$defs/Asset" });
const validateCapabilities = ajv.compile({ $ref: "https://schemas.omgp.dev/v0.1/resources.schema.json#/$defs/Capabilities" });
const validateGenerationPage = ajv.compile({ $ref: "https://schemas.omgp.dev/v0.1/resources.schema.json#/$defs/GenerationPage" });

let baseUrl = configuredBaseUrl;
let localServer;
let localPort;

async function freePort() {
  const server = createServer();
  server.listen(0, "127.0.0.1");
  await once(server, "listening");
  const { port } = server.address();
  await new Promise((resolve, reject) => server.close((error) => error ? reject(error) : resolve()));
  return port;
}

async function startSimulator() {
  localPort = await freePort();
  localServer = spawn("python3", [path.join(root, "simulator/server.py"), "--host", "127.0.0.1", "--port", String(localPort), "--task-delay", "0.5"], {
    cwd: root,
    stdio: ["ignore", "pipe", "pipe"],
  });
  let output = "";
  localServer.stdout.setEncoding("utf8");
  localServer.stderr.setEncoding("utf8");
  localServer.stdout.on("data", (chunk) => { output += chunk; });
  localServer.stderr.on("data", (chunk) => { output += chunk; });
  for (let attempt = 0; attempt < 50; attempt += 1) {
    if (localServer.exitCode !== null) throw new Error(`simulator exited early: ${output}`);
    try {
      const response = await fetch(`http://127.0.0.1:${localPort}/v1/models/${modelImage}/capabilities`, {
        headers: apiHeaders(),
      });
      if (response.ok) return `http://127.0.0.1:${localPort}`;
    } catch {
      // The listener has not started yet.
    }
    await new Promise((resolve) => setTimeout(resolve, 50));
  }
  throw new Error(`simulator did not become ready: ${output}`);
}

before(async () => {
  if (!baseUrl) baseUrl = await startSimulator();
});

after(async () => {
  if (localServer && localServer.exitCode === null) {
    localServer.kill("SIGTERM");
    await once(localServer, "exit");
  }
});

function apiHeaders(extra = {}) {
  return {
    Authorization: `Bearer ${token}`,
    "OMGP-Version": protocolVersion,
    ...extra,
  };
}

async function api(method, urlPath, { json, bytes, headers = {}, signal } = {}) {
  const requestHeaders = apiHeaders(headers);
  let body;
  if (json !== undefined) {
    requestHeaders["Content-Type"] = "application/json";
    body = JSON.stringify(json);
  } else if (bytes !== undefined) {
    body = bytes;
  }
  const response = await fetch(new URL(urlPath, `${baseUrl}/`), { method, headers: requestHeaders, body, signal });
  const contentType = response.headers.get("content-type") ?? "";
  const raw = new Uint8Array(await response.arrayBuffer());
  let value = raw;
  if (contentType.includes("json")) value = JSON.parse(new TextDecoder().decode(raw));
  return { receivedAt: Date.now(), status: response.status, value, headers: response.headers, contentType };
}

function assertGeneration(response, message) {
  assert.equal(response.value.object, "generation", message);
  assert.equal(validateGeneration(response.value), true, `${message}: ${JSON.stringify(validateGeneration.errors)}`);
  assert.equal(response.headers.get("omgp-version"), protocolVersion, `${message}: version echo`);
  assert.ok(response.headers.get("x-request-id"), `${message}: request ID`);
  assert.equal(response.headers.get("cache-control"), "private, no-store", `${message}: cache policy`);
}

function assertProblem(response, status, code, param) {
  assert.equal(response.status, status);
  assert.equal(validateProblem(response.value), true, JSON.stringify(validateProblem.errors));
  assert.equal(response.value.status, status);
  assert.equal(response.value.code, code);
  assert.equal(response.headers.get("x-request-id"), response.value.request_id);
  assert.match(response.contentType, /application\/problem\+json/);
  if (param) assert.equal(response.value.param, param);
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
    ajv.compile(operation.request_schema);
  }
}

async function waitForTerminal(initial, {
  now = Date.now,
  sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms)),
  jitter = () => Math.floor(Math.random() * 200),
  seconds = Number(process.env.OMGP_COMPAT_WAIT_SECONDS ?? 600),
  read = (id, remaining) => api("GET", `/v1/generations/${id}`, { signal: AbortSignal.timeout(remaining) }),
  validate = (r) => assertGeneration(r, "generation poll"),
} = {}) {
  assert.ok(Number.isSafeInteger(seconds) && seconds > 0 && seconds <= 86400, "invalid polling budget");
  const { id, deadline_at } = initial.value;
  const stop = Math.min(initial.receivedAt + seconds * 1000, Date.parse(deadline_at) + 30_000);
  let response = initial;
  let backoff = 1000;
  while (!["succeeded", "partial", "failed", "cancelled"].includes(response.value.status)) {
    const retry = response.headers.get("retry-after");
    assert.match(retry ?? "", /^[1-9][0-9]*$/, "active generation requires Retry-After");
    const delay = Math.max(Number(retry) * 1000, backoff) + jitter();
    if (now() + delay >= stop) throw new Error(`generation ${id} is still active at polling budget`);
    await sleep(delay);
    if (now() >= stop) throw new Error(`polling budget exhausted for generation ${id}`);
    try {
      response = await read(id, stop - now());
    } catch (cause) {
      throw new Error(`poll failed for generation ${id}; recover by ID`, { cause });
    }
    assert.equal(response.status, 200);
    validate(response);
    assert.equal(response.value.id, id);
    backoff = Math.min(backoff * 2, 5000);
  }
  return response;
}

test("polling honors whole seconds, long jobs and the original ID", async () => {
  for (const seconds of [1, 3, 5, 12]) {
    let clock = 0;
    const initial = {
      receivedAt: 0, headers: new Headers({ "retry-after": String(seconds) }),
      value: { id: "gen_slow", deadline_at: new Date(120000).toISOString(), status: "queued" },
    };
    const fake = {
      now: () => clock, jitter: () => 0, validate: () => {},
      sleep: async (ms) => { assert.ok(ms >= seconds * 1000); clock += ms; },
      read: async (id) => ({ ...initial, status: 200, value: { id, status: clock >= 60000 ? "succeeded" : "running" } }),
    };
    await assert.rejects(waitForTerminal(initial, { ...fake, seconds: 1 }), /gen_slow/);
    assert.equal(clock, 0);
    assert.equal((await waitForTerminal(initial, { ...fake, seconds: 120 })).value.status, "succeeded");
    assert.ok(clock >= 60000 && clock < 120000);
  }
});

test("HTTP compatibility: discover, submit, recover, validate, download and reuse", async (t) => {
  const capabilityResponse = await api("GET", `/v1/models/${encodeURIComponent(modelImage)}/capabilities`);
  assert.equal(capabilityResponse.status, 200);
  assert.equal(capabilityResponse.headers.get("omgp-version"), protocolVersion);
  assert.ok(capabilityResponse.headers.get("x-request-id"));
  assert.equal(validateCapabilities(capabilityResponse.value), true, JSON.stringify(validateCapabilities.errors));
  assert.equal(capabilityResponse.value.model, modelImage);
  assert.equal(typeof capabilityResponse.value.asset_upload, "boolean");
  assertCapabilitySemantics(capabilityResponse.value);
  const imageCapability = capabilityResponse.value.operations.find((item) => item.operation === "image.generate");
  assert.ok(imageCapability, "configured image model advertises image.generate");
  const validateImageRequest = ajv.compile(imageCapability.request_schema);
  const requestBody = {
    model: modelImage,
    operation: "image.generate",
    input: [{ type: "text", role: "prompt", text: "A compatibility suite lighthouse." }],
    parameters: { count: 1 },
  };
  assert.equal(validateImageRequest({ input: requestBody.input, parameters: requestBody.parameters }), true, JSON.stringify(validateImageRequest.errors));

  const invalid = await api("POST", "/v1/generations", {
    json: { ...requestBody, parameters: { count: 0 } },
    headers: { "Idempotency-Key": `compat-invalid-${crypto.randomUUID()}` },
  });
  assertProblem(invalid, 422, "invalid_input", "/parameters/count");

  const key = `compat-${crypto.randomUUID()}`;
  const created = await api("POST", "/v1/generations", {
    json: requestBody,
    headers: { "Idempotency-Key": key },
  });
  assert.equal(created.status, 202, "default creation is asynchronous");
  assertGeneration(created, "creation response");
  assert.equal(created.value.status, "queued");
  assert.ok(created.headers.get("location"));
  assert.ok(Number(created.headers.get("retry-after")) >= 1);
  const generationId = created.value.id;

  const duplicate = await api("POST", "/v1/generations", {
    json: requestBody,
    headers: { "Idempotency-Key": key },
  });
  assert.ok([200, 202].includes(duplicate.status));
  assertGeneration(duplicate, "same-key replay");
  assert.equal(duplicate.value.id, generationId, "same body and key keep the same generation");

  const conflict = await api("POST", "/v1/generations", {
    json: { ...requestBody, input: [{ type: "text", role: "prompt", text: "Different intent." }] },
    headers: { "Idempotency-Key": key },
  });
  assertProblem(conflict, 409, "idempotency_conflict");

  const byKey = await api("GET", "/v1/generations/by-key", { headers: { "Idempotency-Key": key } });
  assert.equal(byKey.status, 200, "by-key recovery is a read response");
  assertGeneration(byKey, "by-key recovery");
  assert.equal(byKey.value.id, generationId);
  assert.equal(byKey.headers.get("location"), `/v1/generations/${generationId}`);
  if (["queued", "running"].includes(byKey.value.status)) assert.ok(Number(byKey.headers.get("retry-after")) >= 1);

  const terminal = await waitForTerminal(created);
  assert.equal(terminal.value.status, "succeeded");
  assert.equal(terminal.value.usage.image_count, 1);
  const primary = terminal.value.outputs.find((item) => item.role === "primary");
  assert.ok(primary, "successful generation has a primary output");
  const assetMetadata = await api("GET", `/v1/assets/${primary.id}`);
  assert.equal(assetMetadata.status, 200);
  assert.equal(validateAsset(assetMetadata.value), true, JSON.stringify(validateAsset.errors));
  const downloaded = await api("GET", `/v1/assets/${primary.id}/content`);
  assert.equal(downloaded.status, 200);
  assert.ok(downloaded.value.length > 0);

  if (capabilityResponse.value.asset_upload) {
    const uploaded = await api("POST", "/v1/assets", { bytes: downloaded.value, headers: { "Content-Type": "image/png" } });
    assert.equal(uploaded.status, 201);
    assert.equal(validateAsset(uploaded.value), true, JSON.stringify(validateAsset.errors));
    const uploadedContent = await api("GET", `/v1/assets/${uploaded.value.id}/content`);
    assert.deepEqual([...uploadedContent.value], [...downloaded.value]);
  } else {
    t.diagnostic("direct asset upload skipped because the model capability disables it");
  }

  const editCapabilities = await api("GET", `/v1/models/${encodeURIComponent(modelImageEdit)}/capabilities`);
  if (editCapabilities.status === 200) assertCapabilitySemantics(editCapabilities.value);
  if (editCapabilities.status === 200 && editCapabilities.value.operations.some((item) => item.operation === "image.edit")) {
    const edit = await api("POST", "/v1/generations", {
      json: {
        model: modelImageEdit,
        operation: "image.edit",
        input: [
          { type: "image", role: "source_image", asset_id: primary.id },
          { type: "text", role: "prompt", text: "Keep the image unchanged for this protocol check." },
        ],
        parameters: { count: 1 },
      },
      headers: { "Idempotency-Key": `compat-edit-${crypto.randomUUID()}`, Prefer: "wait=1" },
    });
    assert.ok([200, 202].includes(edit.status));
    assertGeneration(edit, "asset reuse in edit");
    assert.equal(edit.headers.get("preference-applied"), "wait=1");
    assert.equal((await waitForTerminal(edit)).value.status, "succeeded");
  } else if (editCapabilities.status === 404) {
    t.diagnostic(`asset reuse in image editing skipped because ${modelImageEdit} is not available`);
  } else if (editCapabilities.status === 200) {
    t.diagnostic(`asset reuse in image editing skipped because ${modelImageEdit} does not advertise image.edit`);
  } else {
    assert.equal(editCapabilities.status, 200, "image edit capability lookup may be skipped only when its model is not found");
  }

  if (imageCapability.features.includes("events")) {
    const events = await api("GET", `/v1/generations/${generationId}/events`, { headers: { Accept: "text/event-stream" } });
    assert.equal(events.status, 200);
    assert.match(events.contentType, /text\/event-stream/);
    assert.match(new TextDecoder().decode(events.value), /generation\.(?:snapshot|updated)/);
  } else {
    t.diagnostic("SSE check skipped because the model does not advertise events");
  }

  const videoCapabilities = await api("GET", `/v1/models/${encodeURIComponent(modelVideo)}/capabilities`);
  if (videoCapabilities.status === 200) {
    assertCapabilitySemantics(videoCapabilities.value);
    const videoCapability = videoCapabilities.value.operations.find((item) => item.operation === "video.generate");
    if (videoCapability) {
      const videoBody = {
        model: modelVideo,
        operation: "video.generate",
        input: [{ type: "text", role: "prompt", text: "A compatibility suite video." }],
        parameters: { duration_seconds: 5 },
      };
      const validateVideoRequest = ajv.compile(videoCapability.request_schema);
      assert.equal(validateVideoRequest({ input: videoBody.input, parameters: videoBody.parameters }), true, JSON.stringify(validateVideoRequest.errors));
      const videoCreate = await api("POST", "/v1/generations", {
        json: videoBody,
        headers: { "Idempotency-Key": `compat-video-${crypto.randomUUID()}`, Prefer: "wait=1" },
      });
      assert.ok([200, 202].includes(videoCreate.status));
      assertGeneration(videoCreate, "video creation response");
      const videoTerminal = ["succeeded", "partial", "failed", "cancelled"].includes(videoCreate.value.status)
        ? videoCreate
        : await waitForTerminal(videoCreate);
      assert.equal(videoTerminal.value.status, "succeeded");
      assert.equal(videoTerminal.value.usage.video_seconds, 5);
      assert.ok(videoTerminal.value.outputs.some((item) => item.type === "video" && item.role === "primary"));
    } else {
      t.diagnostic(`video generation check skipped because ${modelVideo} does not advertise it`);
    }
  } else if (videoCapabilities.status === 404) {
    t.diagnostic(`video generation check skipped because ${modelVideo} is unavailable`);
  } else {
    assert.equal(videoCapabilities.status, 200, "video capability lookup may be skipped only when its model is not found");
  }

  const cancelCapabilityResponse = await api("GET", `/v1/models/${encodeURIComponent(modelAudio)}/capabilities`);
  if (cancelCapabilityResponse.status !== 200 && cancelCapabilityResponse.status !== 404) {
    assert.equal(cancelCapabilityResponse.status, 200, "cancellation capability lookup may be skipped only when its model is not found");
  }
  if (cancelCapabilityResponse.status === 200) assertCapabilitySemantics(cancelCapabilityResponse.value);
  const cancelCapability = cancelCapabilityResponse.status === 200
    ? cancelCapabilityResponse.value.operations.find((item) => item.features.includes("cancel"))
    : undefined;
  if (cancelCapability) {
    const cancelCreate = await api("POST", "/v1/generations", {
      json: {
        model: modelAudio,
        operation: cancelCapability.operation,
        input: [{
          type: "text",
          role: cancelCapability.operation === "speech.synthesize" ? "script" : "prompt",
          text: "A short cancellation check.",
        }],
      },
      headers: { "Idempotency-Key": `compat-cancel-${crypto.randomUUID()}` },
    });
    assert.equal(cancelCreate.status, 202);
    const cancelled = await api("POST", `/v1/generations/${cancelCreate.value.id}/cancel`);
    assert.ok([200, 202].includes(cancelled.status));
    assertGeneration(cancelled, "cancellation response");
  }

  const listed = await api("GET", "/v1/generations?limit=10");
  assert.equal(listed.status, 200);
  assert.equal(validateGenerationPage(listed.value), true, JSON.stringify(validateGenerationPage.errors));
  assert.ok(Array.isArray(listed.value.data));
  assert.equal(listed.value.next_cursor === null || typeof listed.value.next_cursor === "string", true);
});
