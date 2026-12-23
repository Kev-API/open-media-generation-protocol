# Generations and bounded waiting

[Core](overview.md) · [Request example](../../README.md#follow-one-generation) · [Lost response](idempotency.md)

## POST /v1/generations

Send the [common headers](overview.md#http-contract), `Content-Type: application/json` and a fresh [Idempotency-Key](idempotency.md). Submit one object.

| Field | Rule |
|---|---|
| `model`, `operation` | Required nonempty strings. Select a provider model and a supported operation. |
| `input` | Required nonempty ordered array of [input objects](capabilities.md). |
| `parameters` | Optional object. Apply the advertised defaults on first admission only. |
| `metadata` | Optional map of string keys to string values. Returned only to authorized readers. Never put secrets here. |
| `webhook` | Optional object with required `destination_id` of a [verified registration](webhooks.md). Omit to disable notifications. |

A callback reference is `"webhook":{"destination_id":"whd_1"}`. Callbacks carry no prompt, inputs, metadata or media. After notification, the receiver reads its authorized Generation.

After admission the service MUST persist the generation, its key binding and the intent to dispatch as one atomic decision. Only then may execution begin or success be acknowledged. Synchronous upstream calls run independently of the HTTP connection.

## Choose a wait budget

| Request | Behavior |
|---|---|
| No `Prefer`, `respond-async` alone or `wait=0` | Return the initial accepted `queued` snapshot promptly with `202`. It may be stale when received. |
| `Prefer: wait=N` | Wait up to N whole seconds for this same generation. `respond-async, wait=N` has the same behavior. |
| Terminal at the end of a positive wait | Return `200` with the terminal generation, including failures. |
| Still active when waiting stops | Return `202` and a nonterminal generation. The worker continues. |
| Same-key replay | Read the existing job. Return `200` for terminal or `202` for active after any requested wait. |

Use [RFC 7240 §4.3](https://www.rfc-editor.org/rfc/rfc7240#section-4.3). Preference names are case-insensitive. The first `wait` value wins. Use unsigned decimal seconds, clamp to 120, and ignore malformed or unrelated preferences. Measure from receipt of the complete request, including admission time. If admission consumes the budget, skip waiting. A provider MAY return early to respect network limits. Echo `Preference-Applied: respond-async` only when that preference was requested and applied. Echo `Preference-Applied: wait=N` whenever a valid positive wait preference was applied, including when the wait ends with an active `202`; `N` is the effective clamped budget. A provider that applies both preferences lists both values. Never acknowledge uncertain admission as accepted. A wait budget does not limit job execution or guarantee network latency. Clients SHOULD choose a wait shorter than the smallest applicable client, proxy or server HTTP timeout.

Every successful `POST /v1/generations`, including a same-key replay, MUST include `Location: /v1/generations/{id}`. Every `202` MUST include `Retry-After` in positive whole seconds and a representation of the generation as observed while preparing that response. The representation may already be stale when it arrives. A timeout or disconnect never requests cancellation.

## Read and list

- `GET /v1/generations/{id}` returns `200` and the [current resource](lifecycle.md), including after failure. For active jobs return `Retry-After` as above. Wait at least that long between reads, back off with jitter and keep the ID if the client deadline expires.
- `GET /v1/generations/by-key` performs [read-only recovery](idempotency.md).
- `GET /v1/generations?limit=20` returns `200` with `{"data":[],"next_cursor":null}` for an empty page. Return authorized generations newest first, breaking ties by descending ID. `limit` is 1–100, default 20. Pass an opaque nonempty `next_cursor` as `cursor` for the next page, scoped to the same reader and version. Continue strictly after the previous last pair. A null cursor ends the list. Invalid cursors return `400 invalid_cursor`.
- `POST /v1/generations/{id}/cancel` follows the [cancellation rules](lifecycle.md#cancellation).
