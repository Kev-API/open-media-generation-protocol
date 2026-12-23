# Speech synthesis

[Media profiles](overview.md) · [Request and capability schema](../capabilities.md) · [Asset results](../assets.md)

## Operation and input roles

`speech.synthesize` converts a written script into speech. It requires exactly one `script` text input. A model may advertise one `voice_reference` audio input for voice conditioning or cloning. That role requires explicit provider support, consent controls and source limits from the model capability; an ordinary `reference_audio` is not implicitly a voice-cloning instruction.

| Role | Type | Meaning |
|---|---|---|
| `script` | `text` | Text to be spoken. Preserve its contents and order. |
| `voice_reference` | `audio` | Optional voice-conditioning source, only when advertised. |

Common parameters may include `voice`, BCP 47 `language`, `speed`, `duration_seconds` target and `output_format`. Each is available only when declared. The selected model schema sets bounds and compatible combinations. A voice identifier is scoped to the provider and model; it is not portable between providers.

## Outputs and measurements

Each successful item has one primary `audio` output with actual `duration_seconds` and MIME type. An advertised `subtitle` output uses type `file` and a declared text subtitle MIME type. Timed word alignment or phoneme data is provider-specific unless a later profile standardizes it. `usage.audio_seconds` sums successful primary speech outputs. It is not a character-based billing measure.

## Examples

Valid request for a model that advertises the selected voice and parameters.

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

Invalid because `prompt` belongs to other operation profiles and does not mean spoken script.

```json
{
  "model": "demo-speech",
  "operation": "speech.synthesize",
  "input": [
    {"type": "text", "role": "prompt", "text": "Welcome to the demonstration."}
  ]
}
```
