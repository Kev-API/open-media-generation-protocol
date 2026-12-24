# Open Media Generation Protocol

One API for images, video, music, speech and sound effects. Submit a generation, follow its status, then download or reuse the resulting assets.

**v0.1.0-draft · Unreleased** · [简体中文](README.zh-CN.md) · [For AI agents](ai-context.md) · [Integration guides](guides/README.md) · [OpenAPI](specification/v0.1/openapi/openapi.yaml) · [Compatibility suite](compatibility/README.md) · [Version policy](specification/versioning.md) · [Contribute](CONTRIBUTING.md) · [Apache-2.0](LICENSE)

## Run or integrate the implementation

Start with the [standalone gateway](gateway/README.md) for a local PostgreSQL deployment with a fixture provider. Install the [Python or TypeScript SDK](sdk/README.md) to call it. For embedding, see the [execution model](docs/v1/engineering/implementation.md) and [adapter matrix](docs/v1/engineering/adapter-matrix.md). The available routes cover a subset of the protocol. Paid dispatch is off by default. See the [candidate checklist](docs/v1/engineering/release-candidate.md) before deployment.

## Follow one generation

This preview uses fictional IDs. A working client will need a provider’s `BASE_URL`, authentication and an available model. The repository also includes a zero dependency [local simulator](simulator/README.md) for offline protocol exercises.

**1. Request an image.** Check [the model’s declared inputs](specification/v0.1/capabilities.md) first. Pick a fresh `REQUEST_KEY` for each new generation. Keep the key and the request together so you can recover from a lost response.

```sh
curl --include "$BASE_URL/v1/generations" \
  -H "Authorization: Bearer $API_KEY" \
  -H "OMGP-Version: v0.1.0-draft" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: $REQUEST_KEY" \
  --data '{
    "model": "demo-image",
    "operation": "image.generate",
    "input": [{"type": "text", "role": "prompt", "text": "A lighthouse at dawn"}],
    "parameters": {"count": 1}
  }'
```

**2. Save the ID.** By default, the service returns `202 Accepted` with `Location`, a positive `Retry-After` and the accepted generation snapshot. The image is still in the queue. A `202` confirms admission, not completion.

```json
{
  "id": "gen_1",
  "object": "generation",
  "model": "demo-image",
  "operation": "image.generate",
  "status": "queued",
  "revision": 1,
  "created_at": "2026-12-23T08:00:00Z",
  "updated_at": "2026-12-23T08:00:00Z",
  "deadline_at": "2026-12-23T08:30:00Z",
  "outputs": []
}
```

**3. Check progress.** Use the returned ID and back off between polls. A successful HTTP lookup can still report a running or failed generation.

```sh
curl "$BASE_URL/v1/generations/gen_1" \
  -H "Authorization: Bearer $API_KEY" \
  -H "OMGP-Version: v0.1.0-draft"
```

```json
{
  "id": "gen_1",
  "object": "generation",
  "model": "demo-image",
  "operation": "image.generate",
  "status": "succeeded",
  "revision": 4,
  "created_at": "2026-12-23T08:00:00Z",
  "updated_at": "2026-12-23T08:00:04Z",
  "deadline_at": "2026-12-23T08:30:00Z",
  "finished_at": "2026-12-23T08:00:04Z",
  "progress": 100,
  "outputs": [
    {"id": "asset_1", "index": 0, "type": "image", "role": "primary", "mime_type": "image/png", "width_pixels": 1024, "height_pixels": 1024}
  ],
  "usage": {"image_count": 1}
}
```

**4. Use the output.** Select the primary image by type and role. Download it or pass its ID as `asset_id` to a video model that accepts a first frame.

```sh
curl --fail "$BASE_URL/v1/assets/asset_1/content" \
  -H "Authorization: Bearer $API_KEY" \
  -H "OMGP-Version: v0.1.0-draft" \
  --output lighthouse.png
```

## Choose an operation

| Goal | Operation | Typical input |
|---|---|---|
| Create or edit an image | `image.generate`, `image.edit` | Prompt, optional references or a source image |
| Generate or edit video | `video.generate`, `video.edit` | Prompt, frames or source video |
| Compose music | `music.generate` | Style description and optional lyrics |
| Narrate a script | `speech.synthesize` | Text and voice selection |
| Create sound effects | `audio.generate` | Sound or scene description |

The draft uses the same submission path for all five categories. Check the selected model’s operation schema and capabilities before combining input roles. See the [media profile index](specification/v0.1/media/overview.md) for category rules.

## Where to go next

- **Run locally** with the [cURL, Python and TypeScript examples](examples/README.md). `./scripts/run-local.sh` starts the in-memory simulator and checks discovery, asynchronous submission, by-key recovery, polling and asset download.
- **Check compatibility** with [`npm ci && npm test`](compatibility/README.md). The default suite runs only against the local simulator. A separate command can target a dedicated provider test environment.
- **Choose a task guide** for [quickstart](guides/quickstart.md), [images](guides/images.md), [video](guides/video.md), [audio](guides/audio.md), [recovery](guides/track-and-recover.md) or [events](guides/events-and-webhooks.md).
- **Build a client** from the [OpenAPI 3.1 contract](specification/v0.1/openapi/openapi.yaml). Check the live model capability before validating operation-specific inputs against the returned schema. Fictional examples are grouped under [specification examples](specification/v0.1/examples/).
- **Application developers** can [follow the task lifecycle](ai-context.md) for polling, bounded waits and retries.
- **AI agents** can start with the [documentation index](llms.txt). Repository maintainers have a separate [editing guide](AGENTS.md).
- **Providers** can review [the core contract](specification/v0.1/overview.md), inspect [partial and mixed results](specification/v0.1/media/results.md) and [propose an interoperability case](CONTRIBUTING.md).

[Change history](CHANGELOG.md) · [Security](SECURITY.md)

Initiated and maintained by [Kev API](https://kevapi.com).
