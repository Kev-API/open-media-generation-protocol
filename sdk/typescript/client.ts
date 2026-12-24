import {ROUTES, VERSION} from "./generated.ts";
import type {Capabilities, Generation, GenerationCreate} from "./generated.ts";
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
    const response = await fetch(this.#origin + path.replace("{id}", encodeURIComponent(id)), {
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

  async capabilities(model:string) { return (await this.#call<Capabilities>("getModelCapabilities", model)).value; }
  async get(id:string) { return (await this.#call<Generation>("getGeneration", id)).value; }
  async cancel(id:string) { return (await this.#call<Generation>("cancelGeneration", id)).value; }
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
