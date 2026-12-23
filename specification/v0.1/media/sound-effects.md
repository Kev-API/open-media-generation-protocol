# Sound effects

[Media profiles](overview.md) · [Request and capability schema](../capabilities.md) · [Asset results](../assets.md)

## Operation and input roles

`audio.generate` means sound-effect or environmental-audio generation in v0.1. It is not music composition or speech synthesis. The standard `prompt` role describes the sound to create. An optional `reference_audio` is accepted only when the model advertises it.

| Role | Type | Meaning |
|---|---|---|
| `prompt` | `text` | Sound source, action, environment and desired character. |
| `reference_audio` | `audio` | Optional audio reference for a supported conditioning mode. |

A spoken script uses `speech.synthesize` and role `script`. Lyrics use `music.generate` and role `lyrics`. The server returns `422 invalid_input` for these mismatches and does not silently switch operations.

## Parameters and outputs

`parameters.duration_seconds` is a positive numeric target in seconds when advertised. The model schema defines its supported range. Parameters such as `loop`, `count`, `output_format` and `seed` are model-declared. `loop` describes generated content and does not change the duration unit.

Each successful item has one primary `audio` output with actual `duration_seconds` and MIME type. An advertised alternate take uses another result index, not a second primary in the same item. `usage.audio_seconds` sums the primary output durations.

## Examples

Valid sound-effect request.

```json
{
  "model": "demo-sound",
  "operation": "audio.generate",
  "input": [
    {"type": "text", "role": "prompt", "text": "Soft rain tapping on a wooden windowsill."}
  ],
  "parameters": {"duration_seconds": 8, "loop": false, "output_format": "wav"}
}
```

Invalid for a sound-effects model because a speech script role belongs to another operation.

```json
{
  "model": "demo-sound",
  "operation": "audio.generate",
  "input": [
    {"type": "text", "role": "script", "text": "Please close the door."}
  ]
}
```
