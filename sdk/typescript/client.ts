import {ROUTES, VERSION} from "./generated.ts";
import type {Asset, Capabilities, Generation, GenerationCreate, WebhookDelivery, WebhookDeliveryPage} from "./generated.ts";
export type * from "./generated.ts";

export class Problem extends Error {
  status: number;
  code: string;
  constructor(status: number, code: string) {
    super("OMGP " + status + " " + code);
    this.status = status;
    this.code = code;
  }
}

interface Options {
  key?: string;
  wait?: number;
  body?: GenerationCreate;
  timeout?: number;
  event?: string;
  query?: URLSearchParams;
}

export class Client {
  #token: string;
  #origin: string;

  constructor(origin: string, token: string) {
    const u = new URL(origin);
    const local = u.protocol === "http:" && ["127.0.0.1", "[::1]", "localhost"].includes(u.hostname);
    if ((!local && u.protocol !== "https:") || u.username || u.password || u.pathname !== "/" || u.search || u.hash)
      throw new TypeError("Use an HTTPS origin or local HTTP");
    this.#token = token;
    this.#origin = u.origin;
  }

  async #call<T>(name: keyof typeof ROUTES, id = "", opts: Options = {}): Promise<{value:T, retry:number}> {
    const [method, path] = ROUTES[name];
    const headers = new Headers({Authorization: "Bearer " + this.#token, "OMGP-Version": VERSION});
    if (opts.key) headers.set("Idempotency-Key", opts.key);
    if (opts.wait) headers.set("Prefer", "wait=" + opts.wait);
    if (opts.body) headers.set("Content-Type", "application/json");
    const route = path.replace("{id}", encodeURIComponent(id))
      .replace("{event_id}", encodeURIComponent(opts.event ?? ""));
    const response = await fetch(this.#origin + route + (opts.query ? "?" + opts.query.toString() : ""), {
      method, headers, body: JSON.stringify(opts.body), redirect: "error",
      signal: AbortSignal.timeout(opts.timeout ?? 130000),
    });
    if (!response.ok) {
      const error = await response.json().catch(() => ({}));
      throw new Problem(response.status, error.code ?? "transport_error");
    }
    if (response.headers.get("OMGP-Version") !== VERSION) throw new Problem(response.status, "unsupported_version");
    const value = name === "downloadAsset" ? new Uint8Array(await response.arrayBuffer()) : await response.json();
    return {value, retry: Math.max(1, Number(response.headers.get("Retry-After")) || 1)};
  }

  async deliveries(destination:string, limit = 20, cursor?:string) {
    if (!Number.isInteger(limit) || limit < 1 || limit > 100) throw new RangeError("Invalid delivery page size");
    const query = new URLSearchParams({limit:String(limit)});
    if (cursor !== undefined) query.set("cursor", cursor);
    return (await this.#call<WebhookDeliveryPage>("listWebhookDeliveries", destination, {query})).value;
  }
  async delivery(destination:string, event:string) {
    return (await this.#call<WebhookDelivery>("getWebhookDelivery", destination, {event})).value;
  }
  async redeliver(destination:string, event:string) {
    return (await this.#call<WebhookDelivery>("redeliverWebhook", destination, {event})).value;
  }

  async capabilities(model:string) { return (await this.#call<Capabilities>("getModelCapabilities", model)).value; }
  async get(id:string) { return (await this.#call<Generation>("getGeneration", id)).value; }
  async cancel(id:string) { return (await this.#call<Generation>("cancelGeneration", id)).value; }
  async asset(id:string) { return (await this.#call<Asset>("getAsset", id)).value; }
  async download(id:string) { return (await this.#call<Uint8Array>("downloadAsset", id)).value; }
  async recover(key:string) { return (await this.#call<Generation>("getGenerationByKey", "", {key})).value; }
  async create(body:GenerationCreate, key:string, wait = 0) {
    if (!key || !Number.isInteger(wait) || wait < 0 || wait > 120) throw new RangeError("Set key and wait within 0..120");
    return (await this.#call<Generation>("createGeneration", "", {key, body, wait})).value;
  }
  async wait(job:Generation, seconds=120) {
    const end = Date.now()+seconds*1000;
    let delay = 1000;
    while (["queued","running"].includes(job.status)) {
      if (Date.now()+delay>=end) throw new Error("Wait expired for " + job.id);
      await new Promise(resolve=>setTimeout(resolve,delay));
      const result = await this.#call<Generation>("getGeneration",job.id,{timeout:Math.max(1, Math.ceil(end-Date.now()))});
      job = result.value;
      delay = result.retry*1000;
    }
    return job;
  }
}

export function firstFrame(job:Generation,index=0) {
  const out = job.outputs.find(item=>item.index===index && item.role==="primary" && item.type==="image");
  if (!out) throw new RangeError("No delivered primary image at this index");
  return {type:"image",role:"first_frame",asset_id:out.id} as const;
}

// Call get() if a frame is malformed or the stream ends unexpectedly.
export function eventSnapshot(current: Generation, kind: string, cursor: string, event: unknown): Generation {
  const frame = event as {
    specversion?: string, type?: string, subject?: string,
    data?: {generation?: Generation, revision?: number}
  } | null;
  const job = frame?.data?.generation;
  if (!["generation.updated", "generation.snapshot", "generation.reset"].includes(kind)
      || frame?.specversion !== "1.0" || frame.type !== kind
      || frame.subject !== "generations/" + current.id
      || job?.object !== "generation" || job.id !== current.id
      || job.model !== current.model || job.operation !== current.operation
      || !Number.isSafeInteger(job.revision) || job.revision < 1
      || job.revision !== frame.data?.revision || cursor !== String(job.revision)
      || !Array.isArray(job.outputs)
      || !["queued","running","succeeded","partial","cancelled","failed"].includes(job.status)) {
    throw new TypeError("Event identity or revision mismatch");
  }
  return job.revision > current.revision ? job : current;
}
