# Audio operations

The `audio` media family contains three distinct operations.

| User goal | Operation | Input rule | Usage |
|---|---|---|---|
| Compose music | `music.generate` | One prompt; optional lyrics if supported | `audio_seconds` |
| Speak text | `speech.synthesize` | One script; voice and language are model parameters | `audio_seconds` |
| Create a sound effect | `audio.generate` | One sound prompt, with optional references if declared | `audio_seconds` |

Read the operation's live `request_schema` for duration bounds, output format, voice choices and exclusions. For example, a model can reject lyrics when `instrumental` is true. A category name does not establish that an operation or parameter is available.

Examples cover [music](../specification/v0.1/examples/audio/music.json), [speech](../specification/v0.1/examples/audio/speech.json), [sound effects](../specification/v0.1/examples/audio/sound-effect.json) and [rejected requests](../specification/v0.1/examples/rejected/). `usage.audio_seconds` sums actual successful primary audio durations. Separate stems, captions and other attachments do not add usage. See the [music](../specification/v0.1/media/music.md), [speech](../specification/v0.1/media/speech.md) and [sound-effect](../specification/v0.1/media/sound-effects.md) profiles.
