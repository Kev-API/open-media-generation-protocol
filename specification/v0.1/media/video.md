# Video generation and editing

[Media profiles](overview.md) · [Request and capability schema](../capabilities.md) · [Asset results](../assets.md)

## Operations and input roles

| Operation | Role | Type | Meaning and constraint |
|---|---|---|---|
| `video.generate` | `prompt` | `text` | Generation direction. Required or optional according to the selected conditioning mode. |
| `video.generate` | `first_frame` | `image` | Exact first frame. At most one. |
| `video.generate` | `last_frame` | `image` | Exact final frame. At most one and requires one `first_frame`. |
| `video.generate` | `reference_image` | `image` | Visual reference, not an exact frame. The model declares count and compatibility. |
| `video.generate` | `reference_video` | `video` | Motion or content reference only when advertised. |
| `video.generate` | `reference_audio` | `audio` | Audio reference only when advertised. |
| `video.edit` | `source_video` | `video` | Source video to transform. Exactly one in the base profile. |
| `video.edit` | `prompt` | `text` | Edit instruction. Required or optional according to the model schema. |

A model may support text-to-video, first-frame image-to-video, first/last-frame generation or a multimodal reference mode. The advertised `request_schema` MUST express which modes are valid and which inputs are mutually exclusive. The base `video.edit` schema rejects `first_frame` and `last_frame` alongside `source_video`. A model that intentionally supports such a combination must advertise it explicitly. `last_frame` without `first_frame` is always invalid in v0.1.

## Parameters and outputs

`parameters.duration_seconds`, when advertised, is a positive numeric target in seconds. The capability schema defines accepted values or bounds. A target may be rounded by the model. The actual output duration is returned as `outputs[].duration_seconds`. `resolution`, `width`, `height`, `aspect_ratio`, `fps`, `audio` and `seed` remain model-declared unless a later revision standardizes them. Do not infer units from parameter names that are not defined in the advertised schema.

Each successful item has one primary `video` output. Advertised attachments may include `poster`, `first_frame`, `last_frame`, `subtitle` or `audio_track`. A video container with embedded audio is still one `video` output. A separately returned `audio_track` shares the item's index and is not a second video result. `usage.video_seconds` sums only primary video durations.

## Examples

Valid first/last-frame request for a model that advertises this exact mode.

```json
{
  "model": "demo-video",
  "operation": "video.generate",
  "input": [
    {"type": "text", "role": "prompt", "text": "A slow camera move from dawn into dusk."},
    {"type": "image", "role": "first_frame", "asset_id": "asset_start"},
    {"type": "image", "role": "last_frame", "asset_id": "asset_end"}
  ],
  "parameters": {"duration_seconds": 5}
}
```

Invalid because the final frame has no first frame.

```json
{
  "model": "demo-video",
  "operation": "video.generate",
  "input": [
    {"type": "image", "role": "last_frame", "asset_id": "asset_end"}
  ]
}
```

Reject before admission with `422 invalid_input`. A server must not reinterpret `last_frame` as a reference image.
