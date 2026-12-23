# Generating media · integration preview

**v0.1.0-draft.** Use this page to plan a client. There is no published endpoint, model catalog, SDK or simulator in this repository yet. The [walkthrough](README.md#follow-one-generation) uses fictional IDs. Ask the provider for its API origin, authentication and model IDs before making requests. Send `Authorization: Bearer <token>` and `OMGP-Version: v0.1.0-draft` on every API request. The project homepage is independent of API routing.

## Choose an operation

| User intent | Draft operation | Inputs to check |
|---|---|---|
| Draw or edit an image | `image.generate`, `image.edit` | Prompt, source, references, count |
| Animate a still or edit a video | `video.generate`, `video.edit` | First frame, last frame, references, source video |
| Compose a song | `music.generate` | Style and lyrics |
| Speak text | `speech.synthesize` | Script and voice |
| Create a sound effect | `audio.generate` | Description of the sound |

## Follow the draft flow

1. Read `GET /v1/models/{id}/capabilities` and the matching [media profile](specification/v0.1/media/overview.md) before selecting roles, parameters or units. Validate the `{input, parameters}` object against the operation’s advertised `request_schema`. Never combine roles unless that schema permits the combination.
2. Send `POST /v1/generations` with `model`, `operation`, ordered `input` and any `parameters`. Give each new user intent its own `Idempotency-Key`. Save the key and request before submitting.
3. Save the generation ID. Without `Prefer`, expect a prompt `202` accepted snapshot. Optional `Prefer: wait=120` requests the maximum bounded wait on the same task. Choose a smaller value than the shortest HTTP timeout along the client-to-provider path. If it reaches any terminal state in time, the service returns `200` with that terminal Generation, including failures. If it is still active, it returns `202` with the same ID and `Retry-After`; the wait does not stop the work.
4. If submission times out before the ID arrives, do not create a fresh key. Read `GET /v1/generations/by-key` with the original `Idempotency-Key`. Replaying a POST requires the identical request body and the original key.
5. Read `GET /v1/generations/{id}` until the task reaches a terminal state. Follow the provider’s `Retry-After` and polling guidance. Set a local deadline and return the ID if you stop waiting.
6. Select successful `outputs[]` by `index`, type and role. Apply the category-specific output measure from the media profile. Download with `GET /v1/assets/{id}/content` or pass an authorized output ID as `asset_id` in the next input.

## Recovery

| Observation | Action |
|---|---|
| `queued`, `running` | Keep the same ID and back off between reads. |
| `succeeded`, `partial` | Stop polling. Keep successful outputs and surface any item errors. |
| `failed`, `cancelled` | Stop polling and report the outcome. |
| Lost response | Query the known ID. If only the key is available, replay the identical request within the provider’s deduplication window. Otherwise reconcile before submitting again. |
| Unknown state | Preserve the ID and report the state. Avoid automatic resubmission. |

## Do not infer

- `202` means accepted, not finished. A network timeout does not cancel the task.
- `GET 200` means the read worked. Inspect `generation.status`.
- `cancel` is a request. A successful or partial result can win a running cancellation race.
- An output ID is the resource identity. A signed download URL is temporary. File expiry never rewrites the generation outcome.
- A repeated key must not cause another charge. Actual model execution is exactly-once only if its provider supports idempotency or reconciliation.

See the English normative pages for [request admission](specification/v0.1/generations.md), [canonical idempotency](specification/v0.1/idempotency.md), [task state and cancellation](specification/v0.1/lifecycle.md), [RFC 9457 errors](specification/v0.1/errors.md) and [verified callbacks](specification/v0.1/webhooks.md). Exact media constraints are model-specific. Never infer them from sample IDs.
