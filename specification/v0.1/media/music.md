# Music generation

[Media profiles](overview.md) · [Request and capability schema](../capabilities.md) · [Asset results](../assets.md)

## Operation and input roles

`music.generate` creates one or more tracks. The model declares whether it accepts a description, lyrics, both, or a reference on its own. Preserve the order of repeated inputs when supported.

| Role | Type | Meaning |
|---|---|---|
| `prompt` | `text` | Genre, mood, instrumentation, tempo or arrangement direction. |
| `lyrics` | `text` | Words intended to be sung. This is distinct from a general prompt. |
| `reference_audio` | `audio` | A reference for style, melody or arrangement when advertised. |

## Parameters and outputs

The model may offer `duration_seconds`, `count`, `output_format`, `seed` and a boolean `instrumental`. A value of `true` requests music without vocals. Reject a `lyrics` input together with `instrumental: true` before admission. Adapters using milliseconds convert the requested seconds once. Read actual duration from the resulting audio.

Each successful item has one primary `audio` output with actual `duration_seconds` and MIME type. Advertised attachments may include `stem` audio outputs, `cover_art` images and `lyrics` files. A `stem` output requires a nonempty `label` such as a track name, with labels unique within that item. All attachments share the item's index. `usage.audio_seconds` sums the primary music durations and excludes stems.

## Examples

Valid for fictional `demo-music`. One prompt is required. Optional inputs are one lyrics entry, the `instrumental` flag, a target of 30–120 whole seconds and the `mp3` format.

```json
{
  "model": "demo-music",
  "operation": "music.generate",
  "input": [
    {"type": "text", "role": "prompt", "text": "Warm, restrained jazz with brushed drums."},
    {"type": "text", "role": "lyrics", "text": "Streetlights glow as the evening settles."}
  ],
  "parameters": {"duration_seconds": 90, "output_format": "mp3"}
}
```

Invalid because lyrics must be text. Expect `422 invalid_input` at `/input/1/type`.

```json
{
  "model": "demo-music",
  "operation": "music.generate",
  "input": [
    {"type": "text", "role": "prompt", "text": "A quiet jazz ballad."},
    {"type": "image", "role": "lyrics", "asset_id": "asset_cover"}
  ]
}
```

Invalid because the request selects instrumental music and supplies words to sing. Expect `422 invalid_input` at `/parameters/instrumental`.

```json
{
  "model": "demo-music",
  "operation": "music.generate",
  "input": [
    {"type": "text", "role": "prompt", "text": "A quiet jazz ballad."},
    {"type": "text", "role": "lyrics", "text": "Streetlights glow."}
  ],
  "parameters": {"instrumental": true}
}
```
