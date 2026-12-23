#!/usr/bin/env python3
"""Small, deterministic OMGP simulator for local examples.

The simulator is deliberately an in-memory teaching server. It never calls a
model provider, stores data on disk, or treats its placeholder bytes as real
media. The protocol envelope and recovery behavior are the useful parts.
"""

from __future__ import annotations

import argparse
import base64
import hashlib
import json
import re
import struct
import threading
import time
import uuid
from datetime import datetime, timedelta, timezone
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import parse_qs, urlsplit


VERSION = "v0.1.0-draft"
ROOT = Path(__file__).resolve().parents[1]
SCHEMA_DIR = ROOT / "specification" / "v0.1" / "openapi" / "media"
KEY_RE = re.compile(r"^[A-Za-z0-9._-]{16,128}$")
ASSET_RE = re.compile(r"^asset_[A-Za-z0-9._~-]+$")

PNG_1X1 = base64.b64decode(
    "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="
)


def now_iso() -> str:
    return datetime.now(timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z")


def parse_iso_after(seconds: int) -> str:
    return (datetime.now(timezone.utc) + timedelta(seconds=seconds)).replace(microsecond=0).isoformat().replace("+00:00", "Z")


def load_schema(name: str) -> dict:
    return json.loads((SCHEMA_DIR / f"{name}.schema.json").read_text(encoding="utf-8"))


def operation_capability(operation: str, schema_name: str, input_types: list[str], output_roles: list[dict], features: list[str]) -> dict:
    return {
        "operation": operation,
        "input_types": input_types,
        "request_schema": load_schema(schema_name),
        "output_roles": output_roles,
        "features": features,
    }


COMMON_FEATURES = ["cancel", "events"]
CAPABILITIES = {
    "demo-image": {
        "model": "demo-image",
        "asset_upload": True,
        "operations": [operation_capability(
            "image.generate", "image-generate", ["text"],
            [{"role": "primary", "type": "image", "min_per_item": 1, "max_per_item": 1}], COMMON_FEATURES,
        )],
    },
    "demo-image-edit": {
        "model": "demo-image-edit",
        "asset_upload": True,
        "operations": [operation_capability(
            "image.edit", "image-edit", ["text", "image"],
            [{"role": "primary", "type": "image", "min_per_item": 1, "max_per_item": 1}], COMMON_FEATURES,
        )],
    },
    "demo-video": {
        "model": "demo-video",
        "asset_upload": True,
        "operations": [operation_capability(
            "video.generate", "video-generate", ["text", "image"],
            [
                {"role": "primary", "type": "video", "min_per_item": 1, "max_per_item": 1},
                {"role": "last_frame", "type": "image", "min_per_item": 0, "max_per_item": 1},
                {"role": "audio_track", "type": "audio", "min_per_item": 0, "max_per_item": 1},
            ], COMMON_FEATURES,
        )],
    },
    "demo-video-edit": {
        "model": "demo-video-edit",
        "asset_upload": True,
        "operations": [operation_capability(
            "video.edit", "video-edit", ["text", "video"],
            [{"role": "primary", "type": "video", "min_per_item": 1, "max_per_item": 1}], COMMON_FEATURES,
        )],
    },
    "demo-music": {
        "model": "demo-music",
        "asset_upload": True,
        "operations": [operation_capability(
            "music.generate", "music-generate", ["text"],
            [{"role": "primary", "type": "audio", "min_per_item": 1, "max_per_item": 1}], COMMON_FEATURES,
        )],
    },
    "demo-speech": {
        "model": "demo-speech",
        "asset_upload": True,
        "operations": [operation_capability(
            "speech.synthesize", "speech-synthesize", ["text"],
            [{"role": "primary", "type": "audio", "min_per_item": 1, "max_per_item": 1}], COMMON_FEATURES,
        )],
    },
    "demo-sound": {
        "model": "demo-sound",
        "asset_upload": True,
        "operations": [operation_capability(
            "audio.generate", "audio-generate", ["text"],
            [{"role": "primary", "type": "audio", "min_per_item": 1, "max_per_item": 1}], COMMON_FEATURES,
        )],
    },
}


class Store:
    def __init__(self) -> None:
        self.lock = threading.RLock()
        self.generations: dict[str, dict] = {}
        self.keys: dict[str, tuple[str, str]] = {}
        self.assets: dict[str, dict] = {}
        self.generation_number = 0
        self.asset_number = 0

    def next_generation_id(self) -> str:
        self.generation_number += 1
        return f"gen_{self.generation_number}"

    def next_asset_id(self) -> str:
        self.asset_number += 1
        return f"asset_{self.asset_number}"


STORE = Store()
TASK_DELAY_SECONDS = 0.15


def problem(code: str, title: str, status: int, detail: str, request_id: str, retryable: bool, param: str | None = None) -> dict:
    value = {
        "type": f"urn:omgp:problem:{code.replace('_', '-')}",
        "title": title,
        "status": status,
        "detail": detail,
        "instance": f"urn:omgp:request:{request_id}",
        "code": code,
        "retryable": retryable,
        "request_id": request_id,
    }
    if param:
        value["param"] = param
    return value


def usage_for(operation: str, count: int = 1, duration_seconds: int = 3) -> dict:
    if operation.startswith("image."):
        return {"image_count": count}
    if operation.startswith("video."):
        return {"video_seconds": duration_seconds}
    return {"audio_seconds": duration_seconds}


def validate_input(body: dict, store: Store) -> tuple[str | None, str | None]:
    operation = body.get("operation")
    inputs = body.get("input")
    if not isinstance(inputs, list) or not inputs:
        return "input", "input must be a nonempty array"
    params = body.get("parameters", {})
    if not isinstance(params, dict):
        return "parameters", "parameters must be an object"
    by_role = {item.get("role"): item for item in inputs if isinstance(item, dict)}
    prompt = by_role.get("prompt")
    if operation in {"image.generate", "video.generate", "music.generate", "audio.generate"}:
        if operation == "video.generate" and not prompt and not by_role.get("first_frame"):
            return "/input", "video.generate needs a prompt or first_frame"
        if operation != "video.generate" and (not prompt or prompt.get("type") != "text" or not prompt.get("text")):
            return "/input", "a prompt is required"
    if operation == "image.edit" and "source_image" not in by_role:
        return "/input", "image.edit needs source_image"
    if operation == "video.edit" and "source_video" not in by_role:
        return "/input", "video.edit needs source_video"
    if operation == "speech.synthesize" and (not by_role.get("script") or by_role["script"].get("type") != "text"):
        return "/input/0/role", "speech.synthesize needs script"
    if operation == "music.generate" and params.get("instrumental") is True and "lyrics" in by_role:
        return "/input", "instrumental music cannot include lyrics"
    count = params.get("count", 1)
    if operation == "image.generate" and (not isinstance(count, int) or isinstance(count, bool) or count < 1 or count > 4):
        return "/parameters/count", "count must be an integer from 1 to 4"
    if operation == "video.generate":
        duration = params.get("duration_seconds", 5)
        if duration not in (5, 10):
            return "/parameters/duration_seconds", "duration_seconds must be 5 or 10"
    for index, item in enumerate(inputs):
        if not isinstance(item, dict):
            return f"/input/{index}", "input items must be objects"
        asset_id = item.get("asset_id")
        if asset_id:
            if not isinstance(asset_id, str) or not ASSET_RE.fullmatch(asset_id):
                return f"/input/{index}/asset_id", "invalid asset ID"
            with store.lock:
                asset = store.assets.get(asset_id)
            if not asset:
                return f"/input/{index}/asset_id", "asset was not found"
    return None, None


def placeholder_bytes(operation: str, generation_id: str) -> tuple[bytes, str]:
    if operation.startswith("image."):
        return PNG_1X1, "image/png"
    marker = f"OMGP simulator placeholder\n{operation}\n{generation_id}\n".encode()
    if operation.startswith("video."):
        return marker, "application/x-omgp-simulator-video"
    return marker, "application/x-omgp-simulator-audio"


def output_type(operation: str) -> str:
    if operation.startswith("image."):
        return "image"
    if operation.startswith("video."):
        return "video"
    return "audio"


class Handler(BaseHTTPRequestHandler):
    server_version = "OMGP-Simulator/0.1"

    def log_message(self, fmt: str, *args) -> None:
        print(f"{self.address_string()} - {fmt % args}", flush=True)

    def request_id(self) -> str:
        if not hasattr(self, "_request_id"):
            self._request_id = self.headers.get("X-Request-ID") or f"req_{uuid.uuid4().hex[:12]}"
        return self._request_id

    def auth_error(self) -> dict | None:
        if self.headers.get("OMGP-Version") != VERSION:
            return problem("unsupported_version", "Unsupported version", 400, f"Send OMGP-Version: {VERSION}.", self.request_id(), False)
        if not self.headers.get("Authorization", "").startswith("Bearer "):
            return problem("unauthenticated", "Unauthenticated", 401, "Use a local Bearer token.", self.request_id(), False)
        return None

    def send_json(self, status: int, value: dict, content_type: str = "application/json", headers: dict | None = None) -> None:
        raw = json.dumps(value, ensure_ascii=False, separators=(",", ":")).encode()
        self.send_response(status)
        self.send_header("Content-Type", content_type)
        self.send_header("Content-Length", str(len(raw)))
        self.send_header("OMGP-Version", VERSION)
        self.send_header("X-Request-ID", self.request_id())
        self.send_header("Cache-Control", "private, no-store")
        for key, value in (headers or {}).items():
            self.send_header(key, str(value))
        self.end_headers()
        self.wfile.write(raw)

    def send_problem(self, value: dict) -> None:
        self.send_json(value["status"], value, "application/problem+json")

    def read_body(self) -> bytes:
        length = int(self.headers.get("Content-Length", "0"))
        return self.rfile.read(length)

    def read_json(self) -> dict:
        try:
            value = json.loads(self.read_body())
        except (json.JSONDecodeError, UnicodeDecodeError):
            raise ValueError("body must be valid JSON")
        if not isinstance(value, dict):
            raise ValueError("body must be a JSON object")
        return value

    def route(self):
        return urlsplit(self.path)

    def do_GET(self) -> None:
        if (error := self.auth_error()):
            self.send_problem(error)
            return
        route = self.route()
        parts = [part for part in route.path.split("/") if part]
        if parts == ["v1", "generations"]:
            self.list_generations()
        elif parts == ["v1", "generations", "by-key"]:
            self.get_by_key()
        elif len(parts) == 4 and parts[:2] == ["v1", "models"] and parts[3] == "capabilities":
            self.get_capabilities(parts[2])
        elif len(parts) == 3 and parts[:2] == ["v1", "generations"]:
            self.get_generation(parts[2])
        elif len(parts) == 4 and parts[:2] == ["v1", "generations"] and parts[3] == "events":
            self.get_events(parts[2])
        elif len(parts) == 3 and parts[:2] == ["v1", "assets"]:
            self.get_asset(parts[2])
        elif len(parts) == 4 and parts[:2] == ["v1", "assets"] and parts[3] == "content":
            self.get_asset_content(parts[2])
        else:
            self.send_problem(problem("not_found", "Not found", 404, "The route was not found.", self.request_id(), False))

    def do_POST(self) -> None:
        if (error := self.auth_error()):
            self.send_problem(error)
            return
        route = self.route()
        parts = [part for part in route.path.split("/") if part]
        if parts == ["v1", "generations"]:
            self.create_generation()
        elif len(parts) == 4 and parts[:2] == ["v1", "generations"] and parts[3] == "cancel":
            self.cancel_generation(parts[2])
        elif parts == ["v1", "assets"]:
            self.upload_asset()
        else:
            self.send_problem(problem("not_found", "Not found", 404, "The route was not found.", self.request_id(), False))

    def get_capabilities(self, model: str) -> None:
        capability = CAPABILITIES.get(model)
        if not capability:
            self.send_problem(problem("not_found", "Model not found", 404, "The model is not available in the simulator.", self.request_id(), False))
            return
        self.send_json(200, capability)

    def create_generation(self) -> None:
        key = self.headers.get("Idempotency-Key", "")
        if not KEY_RE.fullmatch(key):
            self.send_problem(problem("invalid_request", "Invalid idempotency key", 400, "Idempotency-Key must contain 16 to 128 ASCII characters.", self.request_id(), False, "/headers/Idempotency-Key"))
            return
        try:
            body = self.read_json()
        except ValueError as exc:
            self.send_problem(problem("invalid_request", "Invalid JSON", 400, str(exc), self.request_id(), False))
            return
        canonical = json.dumps(body, ensure_ascii=False, sort_keys=True, separators=(",", ":"))
        fingerprint = hashlib.sha256(canonical.encode()).hexdigest()
        with STORE.lock:
            binding = STORE.keys.get(key)
            if binding:
                generation_id, original_fingerprint = binding
                if original_fingerprint != fingerprint:
                    self.send_problem(problem("idempotency_conflict", "Idempotency conflict", 409, "The key is already bound to a different request body.", self.request_id(), False))
                    return
                generation = STORE.generations[generation_id]
                self.advance(generation, force=self.wait_seconds() > 0)
                self.respond_generation(generation)
                return
        model = body.get("model")
        operation = body.get("operation")
        capability = CAPABILITIES.get(model)
        if not capability:
            self.send_problem(problem("not_found", "Model not found", 404, "The model is not available in the simulator.", self.request_id(), False, "/model"))
            return
        operation_cap = next((item for item in capability["operations"] if item["operation"] == operation), None)
        if not operation_cap:
            self.send_problem(problem("unsupported_feature", "Unsupported operation", 422, "The model does not advertise this operation.", self.request_id(), False, "/operation"))
            return
        param, detail = validate_input(body, STORE)
        if param:
            self.send_problem(problem("invalid_input", "Invalid input", 422, detail or "The input is not supported.", self.request_id(), False, param))
            return
        with STORE.lock:
            generation_id = STORE.next_generation_id()
            created = time.monotonic()
            generation = {
                "id": generation_id,
                "object": "generation",
                "model": model,
                "operation": operation,
                "status": "queued",
                "revision": 1,
                "created_at": now_iso(),
                "updated_at": now_iso(),
                "deadline_at": parse_iso_after(1800),
                "outputs": [],
                "_created_monotonic": created,
                "_ready_monotonic": created + TASK_DELAY_SECONDS,
                "_running_monotonic": created + min(0.03, TASK_DELAY_SECONDS / 2),
                "_body": body,
            }
            STORE.generations[generation_id] = generation
            STORE.keys[key] = (generation_id, fingerprint)
            self.advance(generation, force=self.wait_seconds() > 0)
        self.respond_generation(generation)

    def wait_seconds(self) -> int:
        value = self.headers.get("Prefer", "")
        match = re.search(r"(?:^|,)\s*wait=(\d+)", value)
        if not match:
            return 0
        return min(120, int(match.group(1)))

    def advance(self, generation: dict, force: bool = False) -> None:
        if generation["status"] in {"succeeded", "partial", "failed", "cancelled"}:
            return
        current = time.monotonic()
        if force or current >= generation["_running_monotonic"]:
            if generation["status"] == "queued":
                generation["status"] = "running"
                generation["revision"] += 1
                generation["updated_at"] = now_iso()
        if force or current >= generation["_ready_monotonic"]:
            self.finish_generation(generation)

    def finish_generation(self, generation: dict) -> None:
        operation = generation["operation"]
        body = generation["_body"]
        count = body.get("parameters", {}).get("count", 1) if operation == "image.generate" else 1
        requested_duration = body.get("parameters", {}).get("duration_seconds", 5 if operation.startswith("video.") else 3)
        duration = requested_duration if isinstance(requested_duration, int) and not isinstance(requested_duration, bool) and requested_duration > 0 else 3
        outputs = []
        for index in range(count):
            raw, mime_type = placeholder_bytes(operation, generation["id"])
            with STORE.lock:
                asset_id = STORE.next_asset_id()
                asset_type = output_type(operation)
                asset = {
                    "id": asset_id,
                    "object": "asset",
                    "type": asset_type,
                    "mime_type": mime_type,
                    "size_bytes": len(raw),
                    "created_at": now_iso(),
                    "expires_at": parse_iso_after(3600),
                    "_bytes": raw,
                }
                if asset_type == "image":
                    asset.update({"width_pixels": 1, "height_pixels": 1})
                else:
                    asset["duration_seconds"] = duration
                STORE.assets[asset_id] = asset
            output = {key: value for key, value in asset.items() if not key.startswith("_")}
            output.update({"index": index, "role": "primary"})
            outputs.append(output)
        generation["status"] = "succeeded"
        generation["revision"] += 1
        generation["updated_at"] = now_iso()
        generation["finished_at"] = generation["updated_at"]
        generation["progress"] = 100
        generation["outputs"] = outputs
        generation["usage"] = usage_for(operation, count, duration)

    def public_generation(self, generation: dict) -> dict:
        return {key: value for key, value in generation.items() if not key.startswith("_")}

    def respond_generation(self, generation: dict, lookup_response: bool = False) -> None:
        value = self.public_generation(generation)
        headers = {"Location": f"/v1/generations/{generation['id']}"}
        wait = self.wait_seconds()
        if wait > 0:
            headers["Preference-Applied"] = f"wait={wait}"
        if lookup_response and generation["status"] in {"queued", "running"}:
            headers["Retry-After"] = 1
            self.send_json(200, value, headers=headers)
            return
        if generation["status"] in {"succeeded", "partial", "failed", "cancelled"}:
            self.send_json(200, value, headers=headers)
        else:
            headers["Retry-After"] = 1
            self.send_json(202, value, headers=headers)

    def get_by_key(self) -> None:
        key = self.headers.get("Idempotency-Key", "")
        with STORE.lock:
            binding = STORE.keys.get(key)
            generation = STORE.generations.get(binding[0]) if binding else None
            if generation:
                self.advance(generation, force=False)
        if not generation:
            self.send_problem(problem("not_found", "Generation not found", 404, "No generation is bound to this key.", self.request_id(), False))
            return
        self.respond_generation(generation, lookup_response=True)

    def get_generation(self, generation_id: str) -> None:
        with STORE.lock:
            generation = STORE.generations.get(generation_id)
            if generation:
                self.advance(generation)
        if not generation:
            self.send_problem(problem("not_found", "Generation not found", 404, "The generation was not found.", self.request_id(), False))
            return
        headers = {"Location": f"/v1/generations/{generation_id}"}
        if generation["status"] in {"queued", "running"}:
            headers["Retry-After"] = 1
        self.send_json(200, self.public_generation(generation), headers=headers)

    def list_generations(self) -> None:
        query = parse_qs(self.route().query)
        limit = min(100, max(1, int(query.get("limit", [20])[0])))
        with STORE.lock:
            values = [self.public_generation(item) for item in STORE.generations.values()]
        self.send_json(200, {"data": list(reversed(values))[:limit], "next_cursor": None})

    def cancel_generation(self, generation_id: str) -> None:
        with STORE.lock:
            generation = STORE.generations.get(generation_id)
            if generation and generation["status"] in {"queued", "running"}:
                generation["status"] = "cancelled"
                generation["revision"] += 1
                generation["updated_at"] = now_iso()
                generation["finished_at"] = generation["updated_at"]
                generation["outputs"] = []
                generation["usage"] = usage_for(generation["operation"], 0, 0)
        if not generation:
            self.send_problem(problem("not_found", "Generation not found", 404, "The generation was not found.", self.request_id(), False))
            return
        self.send_json(200, self.public_generation(generation))

    def get_events(self, generation_id: str) -> None:
        with STORE.lock:
            generation = STORE.generations.get(generation_id)
            if generation:
                self.advance(generation)
        if not generation:
            self.send_problem(problem("not_found", "Generation not found", 404, "The generation was not found.", self.request_id(), False))
            return
        snapshot = json.dumps({
            "specversion": "1.0",
            "id": f"evt_{generation_id}",
            "source": "omgp://simulator/local",
            "type": "generation.snapshot",
            "subject": f"generations/{generation_id}",
            "time": now_iso(),
            "datacontenttype": "application/json",
            "data": {"revision": generation["revision"], "generation": self.public_generation(generation)},
        }, ensure_ascii=False, separators=(",", ":"))
        raw = f"id: {generation['revision']}\nevent: generation.snapshot\ndata: {snapshot}\n\n".encode()
        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream")
        self.send_header("Content-Length", str(len(raw)))
        self.send_header("Cache-Control", "private, no-store")
        self.send_header("OMGP-Version", VERSION)
        self.send_header("X-Request-ID", self.request_id())
        self.end_headers()
        self.wfile.write(raw)

    def upload_asset(self) -> None:
        raw = self.read_body()
        if not raw:
            self.send_problem(problem("invalid_input", "Empty asset", 422, "The upload body is empty.", self.request_id(), False))
            return
        content_type = self.headers.get("Content-Type", "application/octet-stream").split(";", 1)[0]
        asset_type = "image" if content_type.startswith("image/") else "video" if content_type.startswith("video/") else "audio" if content_type.startswith("audio/") else "file"
        dimensions = None
        if content_type == "image/png" and len(raw) >= 24 and raw.startswith(b"\x89PNG\r\n\x1a\n"):
            dimensions = struct.unpack(">II", raw[16:24])
        if asset_type == "image" and not dimensions:
            self.send_problem(problem("unsupported_media_type", "Unsupported media type", 415, "The simulator accepts PNG image uploads only.", self.request_id(), False))
            return
        if asset_type in {"video", "audio"}:
            self.send_problem(problem("unsupported_media_type", "Unsupported media type", 415, "The simulator does not inspect uploaded video or audio metadata.", self.request_id(), False))
            return
        with STORE.lock:
            asset_id = STORE.next_asset_id()
            asset = {"id": asset_id, "object": "asset", "type": asset_type, "mime_type": content_type, "size_bytes": len(raw), "created_at": now_iso(), "expires_at": parse_iso_after(3600), "_bytes": raw}
            if dimensions:
                asset.update({"width_pixels": dimensions[0], "height_pixels": dimensions[1]})
            STORE.assets[asset_id] = asset
        self.send_json(201, {key: value for key, value in asset.items() if not key.startswith("_")}, headers={"Location": f"/v1/assets/{asset_id}"})

    def get_asset(self, asset_id: str) -> None:
        with STORE.lock:
            asset = STORE.assets.get(asset_id)
        if not asset:
            self.send_problem(problem("not_found", "Asset not found", 404, "The asset was not found.", self.request_id(), False))
            return
        self.send_json(200, {key: value for key, value in asset.items() if not key.startswith("_")})

    def get_asset_content(self, asset_id: str) -> None:
        with STORE.lock:
            asset = STORE.assets.get(asset_id)
        if not asset:
            self.send_problem(problem("not_found", "Asset not found", 404, "The asset was not found.", self.request_id(), False))
            return
        raw = asset["_bytes"]
        self.send_response(200)
        self.send_header("Content-Type", asset["mime_type"])
        self.send_header("Content-Length", str(len(raw)))
        self.send_header("Cache-Control", "private, no-store")
        self.send_header("OMGP-Version", VERSION)
        self.send_header("X-Request-ID", self.request_id())
        self.end_headers()
        self.wfile.write(raw)


def main() -> None:
    parser = argparse.ArgumentParser(description="Run the local Open Media Generation Protocol simulator.")
    parser.add_argument("--host", default="127.0.0.1")
    parser.add_argument("--port", type=int, default=8787)
    parser.add_argument("--task-delay", type=float, default=0.15)
    args = parser.parse_args()
    global TASK_DELAY_SECONDS
    TASK_DELAY_SECONDS = max(0.01, args.task_delay)
    server = ThreadingHTTPServer((args.host, args.port), Handler)
    print(f"OMGP simulator listening on http://{args.host}:{server.server_port}", flush=True)
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        server.server_close()


if __name__ == "__main__":
    main()
