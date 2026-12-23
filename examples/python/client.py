#!/usr/bin/env python3
"""Run the OMGP local flow with Python 3 and the standard library only."""

from __future__ import annotations

import json
import os
import time
import urllib.error
import urllib.request
import uuid


BASE_URL = os.environ.get("BASE_URL", "http://127.0.0.1:8787").rstrip("/")
HEADERS = {"Authorization": "Bearer local-dev", "OMGP-Version": "v0.1.0-draft"}


def request(method: str, path: str, body: dict | None = None, extra: dict | None = None) -> tuple[int, dict | bytes, dict]:
    headers = dict(HEADERS)
    if extra:
        headers.update(extra)
    data = None
    if body is not None:
        data = json.dumps(body).encode()
        headers["Content-Type"] = "application/json"
    req = urllib.request.Request(f"{BASE_URL}{path}", data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req) as response:
            raw = response.read()
            content_type = response.headers.get("Content-Type", "")
            value = json.loads(raw) if "json" in content_type else raw
            return response.status, value, dict(response.headers)
    except urllib.error.HTTPError as error:
        raw = error.read()
        value = json.loads(raw) if "json" in error.headers.get("Content-Type", "") else raw
        return error.code, value, dict(error.headers)


def assert_status(actual: int, expected: int | tuple[int, ...]) -> None:
    choices = expected if isinstance(expected, tuple) else (expected,)
    if actual not in choices:
        raise RuntimeError(f"expected HTTP {choices}, got {actual}")


def main() -> None:
    status, capabilities, _ = request("GET", "/v1/models/demo-image/capabilities")
    assert_status(status, 200)
    assert any(item["operation"] == "image.generate" for item in capabilities["operations"])

    key = f"python-{uuid.uuid4().hex}"
    body = {
        "model": "demo-image",
        "operation": "image.generate",
        "input": [{"type": "text", "role": "prompt", "text": "A lighthouse at dawn"}],
        "parameters": {"count": 1},
    }
    status, accepted, _ = request("POST", "/v1/generations", body, {"Idempotency-Key": key})
    assert_status(status, 202)
    generation_id = accepted["id"]

    conflict_body = {**body, "input": [{"type": "text", "role": "prompt", "text": "A different lighthouse"}]}
    status, conflict, _ = request("POST", "/v1/generations", conflict_body, {"Idempotency-Key": key})
    assert_status(status, 409)
    assert conflict["code"] == "idempotency_conflict"

    invalid_key = f"python-invalid-{uuid.uuid4().hex}"
    invalid_body = {**body, "parameters": {"count": 0}}
    status, invalid, _ = request("POST", "/v1/generations", invalid_body, {"Idempotency-Key": invalid_key})
    assert_status(status, 422)
    assert invalid["code"] == "invalid_input"

    # This is the recovery path used after a lost POST response.
    status, recovered, _ = request("GET", "/v1/generations/by-key", extra={"Idempotency-Key": key})
    assert_status(status, (200, 202))
    assert recovered["id"] == generation_id

    for _ in range(20):
        status, generation, headers = request("GET", f"/v1/generations/{generation_id}")
        assert_status(status, 200)
        if generation["status"] in {"succeeded", "partial", "failed", "cancelled"}:
            break
        time.sleep(float(headers.get("Retry-After", "1")) * 0.1)
    else:
        raise RuntimeError("simulator did not reach a terminal state")
    if generation["status"] != "succeeded":
        raise RuntimeError(f"unexpected terminal status: {generation['status']}")

    status, event_stream, _ = request("GET", f"/v1/generations/{generation_id}/events")
    assert_status(status, 200)
    if b"generation.snapshot" not in event_stream:
        raise RuntimeError("SSE snapshot was missing")

    asset_id = next(item["id"] for item in generation["outputs"] if item["role"] == "primary")
    status, content, _ = request("GET", f"/v1/assets/{asset_id}/content")
    assert_status(status, 200)
    if not isinstance(content, bytes) or not content:
        raise RuntimeError("asset content was empty")

    # Reuse the generated asset in an edit request.
    edit_key = f"python-edit-{uuid.uuid4().hex}"
    edit_body = {
        "model": "demo-image-edit",
        "operation": "image.edit",
        "input": [
            {"type": "image", "role": "source_image", "asset_id": asset_id},
            {"type": "text", "role": "prompt", "text": "Add a clear sunrise."},
        ],
    }
    status, edited, _ = request("POST", "/v1/generations", edit_body, {"Idempotency-Key": edit_key, "Prefer": "wait=1"})
    assert_status(status, 200)
    assert edited["status"] == "succeeded"
    print(f"python example passed: {generation_id} -> {asset_id} -> {edited['id']}")


if __name__ == "__main__":
    main()
