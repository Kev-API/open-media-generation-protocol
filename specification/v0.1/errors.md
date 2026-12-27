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

`retryable` is advisory for the HTTP attempt. It never authorizes repeating a paid action with a new key. Reconcile uncertain submissions first. Preserve the original body and key on replay. Send `Retry-After` as required by the [submission](generations.md) and [recovery](idempotency.md) rules.

## Execution errors

After acceptance return the Generation on successful lookup with HTTP `200`. Inspect `error` on `failed` and `item_errors[].error` for item failures. Each detail requires `type`, `code` and a safe `message`. If present, `param` points into the original request. Omit transport-specific fields. Use `urn:omgp:problem:` followed by the code with underscores replaced by hyphens as `type`.

| Code | Applies to | Meaning |
|---|---|---|
| `invalid_input` | Task or item | An accepted input could not be acquired or decoded, or its bytes violated a media constraint. |
| `content_filtered` | Task or item | Generation or delivery was declined by policy. |
| `invalid_output` | Task or item | A required output is missing, unusable or violates the [accepted media profile](media/overview.md#read-results-by-item). |
| `upstream_error`, `internal_error` | Task or item | Upstream execution or local processing failed. |
| `execution_timeout` | Task or item | Execution reached the Generation deadline. An HTTP wait budget has no effect on this code. |
| `all_items_failed` | Task only | All items failed independently with different causes. Supply an error for each index. |
| `item_cancelled` | Item only | A confirmed stop left this item unfinished in a `partial` Generation. |

For a task-wide failure report its cause. When every item failed independently, use the common code if identical. Use `all_items_failed` for mixed causes. [Deadline and cancellation rules](lifecycle.md#outcome-rules) take precedence. A failed item never triggers automatic resubmission. Use the [partial example](media/results.md#four-images-one-filtered) to recover successful items.
