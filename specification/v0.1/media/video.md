# Video generation and editing

[Media profiles](overview.md) · [Discover modes](video-capability.md) · [Mixed results](results.md#one-video-four-files)

## Choose an operation

| Role | Type | Purpose and constraints |
|---|---|---|
| `prompt` | `text` | Direction or edit instruction. The model declares when the prompt is required. |
| `first_frame` | `image` | Starting frame, at most one. |
| `last_frame` | `image` | Ending frame, at most one. Requires a first frame in this profile. |
| `reference_image` | `image` | Subject or style guidance. |
| `reference_video` | `video` | Motion or content guidance. |
| `reference_audio` | `audio` | Sound or timing guidance. |
| `source_video` | `video` | Original to transform. Exactly one for `video.edit`. Excluded from `video.generate`. |

`video.generate` accepts the model's declared text, frame and reference modes. `video.edit` requires the source and may accept a prompt. Additional frame or reference roles during editing require explicit support in the edit schema. Check reference counts, whether audio can stand alone and which modes can be mixed. Preserve the order of references. Never relabel a frame as a reference to pass validation.

## Parameters and outputs

When supported, `duration_seconds` requests a positive target in seconds. `resolution` selects a model-defined size preset, `fps` is frames per second, and `audio` is a boolean requesting an embedded soundtrack. Use [common parameters](../capabilities.md#parameter-semantics) for pixel dimensions, aspect ratio, format, count and seed. Declare exclusions such as a preset combined with explicit dimensions.

Each successful item has one `video` primary. The model may declare `poster`, `first_frame` and `last_frame` images, a `subtitle` file or an `audio_track` audio attachment. Embedded audio is part of the movie. Separate tracks share its index. Sum only actual primary durations in `usage.video_seconds`.

## Generate from frames

Valid for [demo-video](video-capability.md). Reuse two authorized images from the [partial group](results.md#four-images-one-filtered).

```json
{
  "model": "demo-video",
  "operation": "video.generate",
  "input": [
    {"type": "text", "role": "prompt", "text": "A slow camera move from dawn into dusk."},
    {"type": "image", "role": "first_frame", "asset_id": "asset_dawn"},
    {"type": "image", "role": "last_frame", "asset_id": "asset_dusk"}
  ],
  "parameters": {"duration_seconds": 5}
}
```

Invalid because the final frame has no first frame. Expect `422 invalid_input` at `/input/0/role`.

```json
{
  "model": "demo-video",
  "operation": "video.generate",
  "input": [{"type": "image", "role": "last_frame", "asset_id": "asset_dusk"}]
}
```

Invalid for this model. It accepts both roles separately but excludes a reference from frame mode. Expect `422 invalid_input` at `/input/1/role`. Choose the intended mode before submitting.

```json
{
  "model": "demo-video",
  "operation": "video.generate",
  "input": [
    {"type": "image", "role": "first_frame", "asset_id": "asset_dawn"},
    {"type": "image", "role": "reference_image", "asset_id": "asset_noon"}
  ]
}
```

## Edit a clip

Valid for fictional `demo-video-edit`. It accepts one source asset and one instruction. This example reuses the [generated movie](results.md#one-video-four-files).

```json
{
  "model": "demo-video-edit",
  "operation": "video.edit",
  "input": [
    {"type": "video", "role": "source_video", "asset_id": "asset_clip"},
    {"type": "text", "role": "prompt", "text": "Add a light mist over the water."}
  ]
}
```

Invalid because the same input contains two sources. Expect `422 invalid_input` at `/input/0`.

```json
{
  "model": "demo-video-edit",
  "operation": "video.edit",
  "input": [
    {"type": "video", "role": "source_video", "asset_id": "asset_clip", "url": "https://media.example.com/source.mp4"},
    {"type": "text", "role": "prompt", "text": "Add a light mist over the water."}
  ]
}
```
