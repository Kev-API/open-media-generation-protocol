# Errors and retry decisions

[Core](overview.md) · [Admission](generations.md) · [Idempotency](idempotency.md)

## HTTP error response

Use [RFC 9457 Problem Details](https://www.rfc-editor.org/rfc/rfc9457.html) with `Content-Type: application/problem+json`. Transport success does not imply generation success.

```json
{
  "type": "urn:omgp:problem:invalid-input",
  "title": "Invalid input",
  "status": 422,
  "detail": "The input combination is not supported.",
  "instance": "urn:omgp:request:req_01",
  "code": "invalid_input",
  "retryable": false,
  "param": "/input/2/role",
  "request_id": "req_01"
}
```

RFC 9457 members `type`, `title`, `status`, `detail` and `instance` are required. `type` is a stable URI reference, `status` matches HTTP, `instance` identifies this request, and `detail` is nonempty safe text. Stable extensions `code`, `retryable` and `request_id` are required. `retryable` is a boolean and MUST match the registry below for that response context. `param` is an optional JSON Pointer. The server MUST generate the request ID. The `request_id` extension MUST equal the response `X-Request-ID` header. Do not include credentials, signed URLs, prompt contents or upstream response bodies.

## Registry

| HTTP | Code | Retryable | Recovery |
|---|---|---:|---|
| 400 | `invalid_request`, `unsupported_version`, `invalid_cursor`, `invalid_event_cursor` | false | Correct the request or version. An event cursor must be a decimal revision no greater than the current revision. |
| 401 | `unauthenticated` | false | Do not retry unchanged credentials. |
| 403 | `forbidden` | false | Do not retry without changed authorization. |
| 404 | `not_found` | false | Check ID, scope and retention. Never switch to a fresh key. For a by-key miss, replay the identical original request with the same key only within the documented window. |
| 402 | `payment_required` | false | Resolve the provider’s account or funding requirement. No new generation was accepted. |
| 409 | `idempotency_conflict` | false | Resolve key reuse. The original binding is unchanged. |
| 409 | `idempotency_in_progress` | true | Retry the same request or lookup after `Retry-After`, with the same key and body. |
| 409 | `invalid_state` | false | Read the resource before deciding. |
| 422 | `invalid_input`, `unsupported_feature`, `quota_exceeded` | false | Correct input, feature or quota. Do not retry unchanged. |
| 429 | `rate_limited` | true | Honor `Retry-After` with bounded jitter. Preserve the original key and body. |
| 410 | `asset_expired` | false | The file expired. Choose an available input. This is not a generation failure. |
| 413 | `payload_too_large` | false | Reduce input or use an advertised upload flow. |
| 415 | `unsupported_media_type` | false | Correct the declared media type. |
| 500 | `internal_error` | true | Reconcile by ID or key. Retry only the original request and key. |
| 502 | `bad_gateway` | true | A proxy response does not prove whether an earlier request committed. Reconcile by ID or key first. |
| 503 | `service_unavailable`, `admission_unknown` | true | Honor `Retry-After`. Reconcile an unknown admission before a new intent. |
| 504 | `request_timeout` | true | The HTTP result is unknown, not the task. Query by key or known ID. Never create a fresh key to escape the wait. |

Terminal generation and per-item errors use a problem detail with `type`, `code`, `message` and optional `param`, but no HTTP `status`, `instance` or `request_id` is required. Generation detail is returned inside HTTP `200`. Stable `code` and resource state drive client handling; detail text is informational.

`invalid_input`, `upstream_error`, `internal_error` and `execution_timeout` may be terminal codes. Other codes in this registry describe control request failures and MUST NOT be used as task outcomes unless separately defined by a profile.

`retryable` describes the control request in its current context and is advisory. It does not override the identity rules. For a retryable submission, reuse the original key and exact body. Resolve any unknown admission first. Providers SHOULD include positive-integer `Retry-After` on rate limiting, transient overload, active reads and an in-progress admission.
