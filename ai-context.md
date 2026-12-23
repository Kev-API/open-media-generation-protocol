# Generating media · integration preview

**v0.1.0-draft.** Use this page to plan a client. There is no published endpoint, model catalog or SDK in this repository. A zero dependency [local simulator](simulator/README.md) is available for offline protocol exercises. The [walkthrough](README.md#follow-one-generation) uses fictional IDs. Ask the provider for its API origin, authentication and model IDs before making real requests. Send `Authorization: Bearer <token>` and `OMGP-Version: v0.1.0-draft` on every API request. The project homepage is independent of API routing.

## Contract and task guides

- Start with [Quickstart](guides/quickstart.md), then use the [operation guide index](guides/README.md) to choose image, video, audio, recovery or event documentation.
- Generate transport clients from [OpenAPI 3.1](specification/v0.1/openapi/openapi.yaml). The shared resource schemas are under [`specification/v0.1/openapi/schemas/`](specification/v0.1/openapi/schemas/resources.schema.json). Seven request schemas and valid/rejected request examples are grouped under [`specification/v0.1/openapi/media/`](specification/v0.1/openapi/media/image-generate.schema.json) and [`specification/v0.1/examples/`](specification/v0.1/examples/).
- OpenAPI describes stable HTTP envelopes and resources. After discovery, validate the selected operation's `input` and supplied `parameters` against that model's live capability `request_schema`. It is the source of truth for supported roles, combinations, defaults and ranges.
- Run `./scripts/run-local.sh` to exercise the Python simulator and all available client examples without credentials or network access. Simulator data is in memory and its output bytes are placeholders.
- Run `npm ci && npm test` for the machine-readable contract and HTTP compatibility suite. The local command does not use an external base URL. The opt-in provider suite can submit generations, so only point it to a dedicated test account. See [compatibility and version rules](compatibility/README.md) and [versioning](specification/versioning.md).

## Choose an operation

| User intent | Draft operation | Inputs to check |
|---|---|---|
| [Draw or edit an image](specification/v0.1/media/image.md) | `image.generate`, `image.edit` | `prompt`, `reference_image`, one `source_image` for editing, optional `mask` |
| [Generate or edit a video](specification/v0.1/media/video.md) | `video.generate`, `video.edit` | `first_frame`, `last_frame`, references, one `source_video` for editing |
| [Compose a song](specification/v0.1/media/music.md) | `music.generate` | `prompt`, `lyrics`, `reference_audio` |
| [Speak text](specification/v0.1/media/speech.md) | `speech.synthesize` | One `script`, voice selection in `parameters.voice` |
| [Create a sound effect](specification/v0.1/media/sound-effects.md) | `audio.generate` | Sound `prompt`, optional `reference_audio` |

## Follow the draft flow

1. Read `GET /v1/models/{id}/capabilities` and the matching [media profile](specification/v0.1/media/overview.md) before selecting roles, parameters or units. Validate only `input` and supplied `parameters` against `request_schema`. See the [video modes](specification/v0.1/media/video-capability.md). Check `output_roles` for required attachments.
2. Send `POST /v1/generations` with `model`, `operation`, ordered `input` and any `parameters`. Give each new user intent its own `Idempotency-Key`. Save the key and request before submitting.
3. Save the generation ID. Without `Prefer`, expect a prompt `202` accepted snapshot. Optional `Prefer: wait=120` requests the maximum bounded wait on the same task. Choose a smaller value than the shortest HTTP timeout along the client-to-provider path. If it reaches any terminal state in time, the service returns `200` with that terminal Generation, including failures. If it is still active, it returns `202` with the same ID and `Retry-After`. The wait does not stop the work.
4. If submission times out before the ID arrives, do not create a fresh key. Read `GET /v1/generations/by-key` with the original `Idempotency-Key`. Replaying a POST requires the identical request body and the original key.
5. Read `GET /v1/generations/{id}` until the task reaches a terminal state. Follow the provider’s `Retry-After` and polling guidance. Set a local deadline and return the ID if you stop waiting.
6. Select successful `outputs[]` by `index`, type and role. Use the [original result indexes](specification/v0.1/media/results.md) even when one fails. Each successful item has exactly one `primary`. Read `usage.image_count`, `usage.video_seconds` or `usage.audio_seconds` without adding attachments. Download with `GET /v1/assets/{id}/content` or pass an authorized output ID as `asset_id` in the next input.

## Recovery

| Observation | Action |
|---|---|
| `queued`, `running` | Keep the same ID and back off between reads. |
| `succeeded`, `partial` | Stop polling. Keep successful outputs and surface any item errors. |
| `failed`, `cancelled` | Stop polling and report the outcome. |
| Lost response | Query by ID or original key. On a by-key miss, replay the same body and key only within [the recovery window](specification/v0.1/idempotency.md#if-the-first-response-is-lost). |
| `422 invalid_input` | Inspect `param`, recheck the selected capability and correct the request. Avoid retrying unchanged input. |
| Unknown state | Preserve the ID and report the state. Avoid automatic resubmission. |

## Do not infer

- `202` means accepted, not finished. A network timeout does not cancel the task.
- `GET 200` means the read worked. Inspect `generation.status`.
- `cancel` is a request. A successful or partial result can win a running cancellation race.
- An output ID is the resource identity. A signed download URL is temporary. File expiry never rewrites the generation outcome.
- A repeated key must not cause another charge. Actual model execution is exactly-once only if its provider supports idempotency or reconciliation.

See the English normative pages for [request admission](specification/v0.1/generations.md), [canonical idempotency](specification/v0.1/idempotency.md), [task state and cancellation](specification/v0.1/lifecycle.md), [RFC 9457 errors](specification/v0.1/errors.md) and [verified callbacks](specification/v0.1/webhooks.md). Exact media constraints are model-specific. Never infer them from sample IDs.
