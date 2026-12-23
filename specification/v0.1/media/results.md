# Read a Generation with multiple outputs

[Profiles](overview.md) · [Status and cancellation](../lifecycle.md) · [Execution errors](../errors.md#execution-errors)

These examples are complete, fictional `GET /v1/generations/{id}` responses. Check `status` even on HTTP `200`. Group files by `index` before selecting by `role`.

## Four images, one filtered

The [group request](image.md#generate-a-group) asked for four images. Item 2 was filtered. Item 3 keeps its original index even though it is the third entry in `outputs`.

```json
{
  "id": "gen_group",
  "object": "generation",
  "model": "demo-image",
  "operation": "image.generate",
  "status": "partial",
  "revision": 5,
  "created_at": "2026-12-23T09:00:00Z",
  "updated_at": "2026-12-23T09:00:30Z",
  "deadline_at": "2026-12-23T09:30:00Z",
  "finished_at": "2026-12-23T09:00:30Z",
  "outputs": [
    {"id": "asset_dawn", "index": 0, "type": "image", "role": "primary", "mime_type": "image/png", "width_pixels": 1536, "height_pixels": 864},
    {"id": "asset_noon", "index": 1, "type": "image", "role": "primary", "mime_type": "image/png", "width_pixels": 1536, "height_pixels": 864},
    {"id": "asset_dusk", "index": 3, "type": "image", "role": "primary", "mime_type": "image/png", "width_pixels": 1536, "height_pixels": 864}
  ],
  "item_errors": [
    {"index": 2, "error": {"type": "urn:omgp:problem:content-filtered", "code": "content_filtered", "message": "Output declined."}}
  ],
  "usage": {"image_count": 3}
}
```

Stop polling and surface the failed item. Preserve the three successful images. Replaying the same request and key returns this same result. The [video example](video.md#generate-from-frames) reuses the first and fourth items as inputs.

## One video, four files

The [video model](video-capability.md) returned a movie, an audio track, a final frame and captions. The movie and its separate soundtrack are each five seconds long. All files describe item 0.

```json
{
  "id": "gen_clip",
  "object": "generation",
  "model": "demo-video",
  "operation": "video.generate",
  "status": "succeeded",
  "revision": 3,
  "created_at": "2026-12-23T09:01:00Z",
  "updated_at": "2026-12-23T09:04:30Z",
  "deadline_at": "2026-12-23T09:31:00Z",
  "finished_at": "2026-12-23T09:04:30Z",
  "outputs": [
    {"id": "asset_clip", "index": 0, "type": "video", "role": "primary", "mime_type": "video/mp4", "duration_seconds": 5},
    {"id": "asset_track", "index": 0, "type": "audio", "role": "audio_track", "mime_type": "audio/mpeg", "duration_seconds": 5},
    {"id": "asset_end", "index": 0, "type": "image", "role": "last_frame", "mime_type": "image/png", "width_pixels": 1920, "height_pixels": 1080},
    {"id": "asset_captions", "index": 0, "type": "file", "role": "subtitle", "mime_type": "text/vtt"}
  ],
  "usage": {"video_seconds": 5}
}
```

Select `asset_clip` for playback. The client can use `asset_end` as a new first frame if it retains access. A missing optional subtitle would still permit success. An unusable primary would fail the whole item and leave `video_seconds` at zero.

## Other outcomes

| Observed files or errors | Generation and measure |
|---|---|
| One 90-second music mix and two stems labeled `drums` and `bass` | `succeeded` with `audio_seconds` of 90. Both stems have the mix's index. |
| Two requested sound effects measuring 0.75 and 1.5 seconds | `succeeded` with `audio_seconds` of 2.25. Each effect is a separate primary. |
| One valid script, no delivered speech after an upstream failure | `failed` with a task error, empty `outputs` and `audio_seconds` of 0. |
| A queued four-image request is cancelled before dispatch | `cancelled` with empty `outputs` and `image_count` of 0. |
