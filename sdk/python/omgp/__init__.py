"""OMGP HTTP client. The caller owns the durable idempotency key."""
import json
import time
from urllib import request, parse, error
from ._generated import ROUTES, VERSION, Asset, Generation, GenerationCreate, Capabilities, WebhookDelivery, WebhookDeliveryPage


class Problem(Exception):
    def __init__(self, status, code):
        self.status = status
        self.code = code
        super().__init__(f"OMGP {status} {code}")


class _NoRedirect(request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


class Client:
    def __init__(self, origin: str, token: str):
        url = parse.urlsplit(origin)
        if (url.scheme != "https" and not (url.scheme == "http" and url.hostname in ("localhost", "127.0.0.1", "::1"))) or not url.hostname or url.username or url.query or url.fragment or url.path not in ("", "/"):
            raise ValueError("Use an HTTPS origin or local HTTP")
        self.origin = origin.rstrip("/")
        self._token = token
        self._http = request.build_opener(_NoRedirect())

    def _call(self, operation, identifier="", *, key=None, body=None, wait=0, timeout=130, event="", query=None):
        method, path = ROUTES[operation]
        path = path.replace("{id}", parse.quote(identifier, safe=""))
        path = path.replace("{event_id}", parse.quote(event, safe=""))
        if query:
            path += "?" + parse.urlencode(query)
        headers = {"Authorization": "Bearer " + self._token, "OMGP-Version": VERSION}
        if key:
            headers["Idempotency-Key"] = key
        if wait:
            headers["Prefer"] = f"wait={wait}"
        payload = None
        if body is not None:
            headers["Content-Type"] = "application/json"
            payload = json.dumps(body, allow_nan=False).encode()
        req = request.Request(self.origin + path, payload, headers, method=method)
        try:
            with self._http.open(req, timeout=timeout) as res:
                if res.headers.get("OMGP-Version") != VERSION:
                    raise Problem(res.status, "unsupported_version")
                retry = res.headers.get("Retry-After", "1")
                value = res.read() if operation == "downloadAsset" else json.load(res)
                return value, int(retry) if retry.isdecimal() else 1
        except error.HTTPError as exc:
            with exc:
                try:
                    code = json.load(exc)["code"]
                except (KeyError, ValueError, TypeError):
                    code = "transport_error"
            raise Problem(exc.code, code) from None

    def deliveries(self, destination: str, limit: int = 20, cursor: str | None = None) -> WebhookDeliveryPage:
        if type(limit) is not int or not 1 <= limit <= 100:
            raise ValueError("Invalid delivery page size")
        query = {"limit": str(limit)}
        if cursor is not None:
            query["cursor"] = cursor
        return self._call("listWebhookDeliveries", destination, query=query)[0]

    def delivery(self, destination: str, event: str) -> WebhookDelivery:
        return self._call("getWebhookDelivery", destination, event=event)[0]

    def redeliver(self, destination: str, event: str) -> WebhookDelivery:
        return self._call("redeliverWebhook", destination, event=event)[0]

    def capabilities(self, model: str) -> Capabilities:
        return self._call("getModelCapabilities", model)[0]

    def create(self, body: GenerationCreate, key: str, wait: int = 0) -> Generation:
        if not key or type(wait) is not int or not 0 <= wait <= 120:
            raise ValueError("Supply a key and wait between 0 and 120 seconds")
        return self._call("createGeneration", body=body, key=key, wait=wait)[0]

    def recover(self, key: str) -> Generation:
        return self._call("getGenerationByKey", key=key)[0]

    def get(self, identifier: str) -> Generation:
        return self._call("getGeneration", identifier)[0]

    def cancel(self, identifier: str) -> Generation:
        return self._call("cancelGeneration", identifier)[0]

    def asset(self, identifier: str) -> Asset:
        return self._call("getAsset", identifier)[0]

    def download(self, asset_id: str) -> bytes:
        return self._call("downloadAsset", asset_id)[0]

    def wait(self, generation: Generation, seconds: float = 120) -> Generation:
        end = time.monotonic() + seconds
        delay = 1
        while generation["status"] in ("queued", "running"):
            if time.monotonic() + delay >= end:
                raise TimeoutError(generation["id"])
            time.sleep(delay)
            generation, delay = self._call("getGeneration", generation["id"], timeout=max(0.01, end-time.monotonic()))
            delay = max(1, delay)
        return generation


def first_frame(generation: Generation, index: int = 0):
    for out in generation["outputs"]:
        if out["index"] == index and out["role"] == "primary" and out["type"] == "image":
            return {"type": "image", "role": "first_frame", "asset_id": out["id"]}
    raise ValueError("No delivered primary image at this index")


def event_snapshot(current: Generation, kind: str, cursor: str, event: dict) -> Generation:
    """Apply a decoded SSE event. On malformed input, poll Client.get instead."""
    if not isinstance(event, dict) or kind not in ("generation.snapshot", "generation.reset", "generation.updated"):
        raise ValueError("Invalid generation event")
    data = event.get("data")
    job = data.get("generation") if isinstance(data, dict) else None
    if (not isinstance(job, dict) or job.get("object") != "generation"
            or event.get("specversion") != "1.0" or event.get("type") != kind
            or event.get("subject") != "generations/" + current["id"]
            or job.get("id") != current["id"] or job.get("model") != current["model"]
            or job.get("operation") != current["operation"]
            or type(job.get("revision")) is not int or job["revision"] < 1
            or type(data.get("revision")) is not int or data["revision"] != job["revision"]
            or cursor != str(job["revision"]) or not isinstance(job.get("outputs"), list)
            or job.get("status") not in ("queued", "running", "succeeded", "partial", "cancelled", "failed")):
        raise ValueError("Event identity or revision mismatch")
    return job if job["revision"] > current["revision"] else current
