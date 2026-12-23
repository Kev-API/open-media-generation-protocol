/** Run with Node 22+ and its built-in type stripping.
 *  No npm package, API key, network call or model provider is required.
 *
 *   node --experimental-strip-types examples/typescript/client.ts
 */

const baseUrl = (process.env.BASE_URL ?? "http://127.0.0.1:8787").replace(/\/$/, "");
const headers = {
  Authorization: "Bearer local-dev",
  "OMGP-Version": "v0.1.0-draft",
};

type JsonObject = Record<string, any>;

async function request(path: string, init: RequestInit = {}): Promise<{ status: number; value: JsonObject | Uint8Array; headers: Headers }> {
  const response = await fetch(`${baseUrl}${path}`, {
    ...init,
    headers: { ...headers, ...(init.headers ?? {}) },
  });
  const contentType = response.headers.get("content-type") ?? "";
  const value = contentType.includes("json") ? await response.json() : new Uint8Array(await response.arrayBuffer());
  return { status: response.status, value, headers: response.headers };
}

function expectStatus(actual: number, expected: number | number[]): void {
  const choices = Array.isArray(expected) ? expected : [expected];
  if (!choices.includes(actual)) throw new Error(`expected HTTP ${choices.join("/")}, got ${actual}`);
}

async function main(): Promise<void> {
  const capabilities = await request("/v1/models/demo-video/capabilities");
  expectStatus(capabilities.status, 200);

  const key = `typescript-${crypto.randomUUID()}`;
  const body = {
    model: "demo-video",
    operation: "video.generate",
    input: [{ type: "text", role: "prompt", text: "A slow camera move at dawn." }],
    parameters: { duration_seconds: 10 },
  };
  const created = await request("/v1/generations", {
    method: "POST",
    headers: { "Content-Type": "application/json", "Idempotency-Key": key },
    body: JSON.stringify(body),
  });
  expectStatus(created.status, 202);
  const generationId = (created.value as JsonObject).id as string;

  const recovered = await request("/v1/generations/by-key", { headers: { "Idempotency-Key": key } });
  expectStatus(recovered.status, [200, 202]);
  if ((recovered.value as JsonObject).id !== generationId) throw new Error("by-key recovery returned another generation");

  let generation: JsonObject | undefined;
  for (let attempt = 0; attempt < 20; attempt += 1) {
    const current = await request(`/v1/generations/${generationId}`);
    expectStatus(current.status, 200);
    generation = current.value as JsonObject;
    if (["succeeded", "partial", "failed", "cancelled"].includes(generation.status)) break;
    await new Promise((resolve) => setTimeout(resolve, 100));
  }
  if (!generation || generation.status !== "succeeded") throw new Error("simulator did not complete the video");
  if (generation.usage.video_seconds !== 10) throw new Error("video usage did not match the requested duration");

  const assetId = generation.outputs.find((item: JsonObject) => item.role === "primary").id as string;
  if (generation.outputs.find((item: JsonObject) => item.role === "primary").duration_seconds !== 10) {
    throw new Error("video asset duration did not match usage");
  }
  const asset = await request(`/v1/assets/${assetId}/content`);
  expectStatus(asset.status, 200);
  if (!(asset.value instanceof Uint8Array) || asset.value.length === 0) throw new Error("asset content was empty");
  console.log(`TypeScript example passed: ${generationId} -> ${assetId}`);
}

await main();
