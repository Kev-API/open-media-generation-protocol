# Sound effects

[Media profiles](overview.md) · [Request and capability schema](../capabilities.md) · [Asset results](../assets.md)

## Operation and input roles

`audio.generate` creates a sound effect or environmental audio from one text `prompt`. An optional `reference_audio` is accepted only when the model advertises it.

| Role | Type | Meaning |
|---|---|---|
| `prompt` | `text` | Sound source, action, environment and desired character. |
| `reference_audio` | `audio` | Optional audio reference for a supported conditioning mode. |

A spoken script uses `speech.synthesize` and role `script`. Lyrics use `music.generate` and role `lyrics`. The server returns `422 invalid_input` for these mismatches and does not silently switch operations.

## Parameters and outputs

`parameters.duration_seconds` is a positive numeric target in seconds when advertised. The model schema defines its supported range. Parameters such as `loop`, `count`, `output_format` and `seed` are model-declared. `loop` is a boolean requesting a seamless loop. Measure one stored clip regardless of playback repetitions.

Each successful item has one primary `audio` output with actual `duration_seconds` and MIME type. Each requested alternate take has its own result index. `usage.audio_seconds` sums the primary output durations.

## Examples

Valid for fictional `demo-sound`. It takes one prompt and optionally a duration from 0.5 to 30 seconds, a loop flag and WAV output.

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

Invalid because this is a speech script. Expect `422 invalid_input` at `/input/0/role`.

```json
{
  "model": "demo-sound",
  "operation": "audio.generate",
  "input": [
    {"type": "text", "role": "script", "text": "Please close the door."}
  ]
}
```
