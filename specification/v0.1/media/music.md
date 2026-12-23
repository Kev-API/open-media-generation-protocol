# Music generation

[Media profiles](overview.md) · [Request and capability schema](../capabilities.md) · [Asset results](../assets.md)

## Operation and input roles

`music.generate` creates one or more music items. `prompt` is a text description, `lyrics` is text intended for the vocal performance, and `reference_audio` is an optional style or musical reference. A model may accept a prompt, lyrics, both or a reference-only mode. Its `request_schema` defines the valid alternatives and repetitions. Models must declare conflicts such as a provider-specific composition plan that cannot be combined with a prompt.

| Role | Type | Meaning |
|---|---|---|
| `prompt` | `text` | Genre, mood, instrumentation, tempo or arrangement direction. |
| `lyrics` | `text` | Words intended to be sung. This is distinct from a general prompt. |
| `reference_audio` | `audio` | A reference for style, melody or arrangement when advertised. |

A text file, image or video is not a lyrics input. Unsupported role combinations return `422 invalid_input` before acceptance.

## Parameters and outputs

`parameters.duration_seconds`, `count`, `output_format`, `instrumental` and `seed` are optional model capabilities, not universal defaults beyond the common `count` rule. The schema must express parameter bounds and combinations. If the model advertises `instrumental` and lyrics together, it must define whether that combination is valid. It cannot silently ignore lyrics.

Each successful item has one primary `audio` output with actual `duration_seconds` and MIME type. Advertised attachments may include `stem` audio outputs, `cover_art` images and `lyrics` files. A `stem` output requires a nonempty `label` such as a track name, with labels unique within that item. All attachments share the item's index. `usage.audio_seconds` sums the primary music durations and excludes stems.

## Examples

Valid prompt-and-lyrics request for a model that declares both roles.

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

Invalid because `lyrics` must be a text input. The server must reject the mismatch rather than use an unrelated visual reference.

```json
{
  "model": "demo-music",
  "operation": "music.generate",
  "input": [
    {"type": "image", "role": "lyrics", "asset_id": "asset_cover"}
  ]
}
```
