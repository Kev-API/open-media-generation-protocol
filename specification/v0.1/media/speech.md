# Speech synthesis

[Media profiles](overview.md) · [Request and capability schema](../capabilities.md) · [Asset results](../assets.md)

## Operation and input roles

`speech.synthesize` converts a written script into speech. It requires exactly one `script` text input. A model may advertise one `voice_reference` audio input for voice conditioning or cloning. The provider MUST verify authorization and consent for the reference. Never infer consent from possession of the file or accept `reference_audio` as a substitute.

| Role | Type | Meaning |
|---|---|---|
| `script` | `text` | Text to be spoken. Preserve its contents and order. |
| `voice_reference` | `audio` | Optional voice-conditioning source, only when advertised. |

## Parameters

When offered, `voice` is an identifier scoped to a provider and model, `language` a BCP 47 tag and `speed` a positive multiplier where 1.0 is the normal speaking rate. A model may declare `duration_seconds` and `output_format`. The schema must state whether `voice` can be combined with `voice_reference` and whether a duration target can be combined with `speed`.

## Outputs and measurements

Each successful item has one primary `audio` output with actual `duration_seconds` and MIME type. An advertised `subtitle` output uses type `file` and a declared text subtitle MIME type. Timed word alignment or phoneme data is provider-specific unless a later profile standardizes it. `usage.audio_seconds` sums successful primary speech outputs. Billing units remain provider-specific.

## Examples

Valid for fictional `demo-speech`. It requires a script and `voice_1`. Optional settings include `en-US`, speed from 0.5 to 2.0 and MP3 output.

```json
{
  "model": "demo-speech",
  "operation": "speech.synthesize",
  "input": [
    {"type": "text", "role": "script", "text": "Welcome to the demonstration."}
  ],
  "parameters": {"voice": "voice_1", "language": "en-US", "speed": 1.0, "output_format": "mp3"}
}
```

Invalid because spoken words require `script`. Expect `422 invalid_input` at `/input/0/role`.

```json
{
  "model": "demo-speech",
  "operation": "speech.synthesize",
  "input": [
    {"type": "text", "role": "prompt", "text": "Welcome to the demonstration."}
  ],
  "parameters": {"voice": "voice_1"}
}
```
