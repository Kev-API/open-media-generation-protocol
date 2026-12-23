# Open Media Generation Protocol

One API for images, video, music, speech and sound effects. Submit a generation, follow its status, then download or reuse the resulting assets.

**v0.1.0-draft · Unreleased** · [简体中文](README.zh-CN.md) · [For AI agents](ai-context.md) · [Contribute](CONTRIBUTING.md) · [Apache-2.0](LICENSE)

## Follow one generation

This preview uses fictional IDs. The repository contains design documents only. A working client will need a provider’s `BASE_URL`, authentication and an available model. The local simulator is planned.

**1. Request an image.** Pick a fresh `REQUEST_KEY` for each new generation. Keep the key and the request together so you can recover from a lost response.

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
  ]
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

The draft uses the same submission path for all five categories. Check the selected model’s operation schema and capabilities before combining input roles.

## Where to go next

- **Application developers** can [follow the task lifecycle](ai-context.md) for polling, bounded waits and retries.
- **AI agents** can start with the [documentation index](llms.txt). Repository maintainers have a separate [editing guide](AGENTS.md).
- **Providers** can [propose an interoperability case](CONTRIBUTING.md). The core specification comes first, followed by media schemas, a simulator and conformance tests.

[Change history](CHANGELOG.md) · [Security](SECURITY.md)

Initiated and maintained by [Kev API](https://kevapi.com).
