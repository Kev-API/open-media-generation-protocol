# Media profiles · v0.1.0-draft

[Core protocol](../overview.md) · [Model capabilities](../capabilities.md) · [Asset results](../assets.md)

This profile set defines five generation categories over the same `POST /v1/generations` resource. Operation IDs identify intent. The selected model's advertised schema decides which roles and parameter combinations it accepts.

## Operations at a glance

| Category | Operation IDs | Primary result | Standard output measure |
|---|---|---|---|
| Image | `image.generate`, `image.edit` | `image` | `usage.image_count` |
| Video | `video.generate`, `video.edit` | `video` | `usage.video_seconds` |
| Music | `music.generate` | `audio` | `usage.audio_seconds` |
| Speech | `speech.synthesize` | `audio` | `usage.audio_seconds` |
| Sound effects | `audio.generate` | `audio` | `usage.audio_seconds` |

`audio.generate` means sound-effect generation in v0.1. Music and speech have their own operation IDs. Transcription, separation, dubbing, realtime sessions, 3D and video-to-music are outside these five profiles.

## Inputs and capability discovery

Every v0.1 input MUST include `type` and a profile-defined, case-sensitive `role`. Text inputs also require a nonempty `text`. Image, video, audio and schema-declared `file` inputs require exactly one of `asset_id` or an absolute HTTPS `url`. A `file` role also declares accepted MIME types. The input order is preserved. A role has meaning only for its declared operation and type. Providers MUST reject unknown roles, excessive repetitions and unsupported combinations before admission with `422 invalid_input`; they MUST NOT silently discard or reinterpret an input.

Each operation capability MUST include:

- `input_types`, the union of media types accepted by its schema.
- `request_schema`, a JSON Schema 2020-12 object schema for exactly `input` and optional `parameters`. It declares role counts, alternatives, mutual exclusions and parameter dependencies. The server validates the same constraints.
- `output_roles`, a list of output `role` and `type` pairs with `min_per_item` and `max_per_item`. The single `primary` role is required once for every successful item. If a role can repeat, its outputs require a stable nonempty `label` unique within that item.
- `features`, for optional cancellation, events and webhook support as defined by the core protocol.

The full Generation body also has `model`, `operation`, `metadata` and `webhook`. The `request_schema` scopes only to the operation-dependent `input` and `parameters` members. Parameter defaults are applied on first admission. A model-specific combination the schema cannot express MUST be documented with the capability and still rejected before admission. P04 will define and validate the exact wire schema.

`parameters.count`, when advertised, is a positive integer number of result items. Its default is `1`. For requested count `n`, primary results use indexes `0` through `n-1`. If count is not advertised, the request yields one result item. A provider may advertise a smaller maximum than the model's upstream.

## Outputs and measurements

Every output has the P02 fields `id`, `index`, `type`, `role` and `mime_type`. Every output belonging to one requested item uses that item's index. Attachments never consume another index. A successful item has exactly one `primary` output of the category's primary type. Optional attachments may be absent without failing the item unless the advertised output profile requires them.

Image outputs report positive integer `width_pixels` and `height_pixels`. Video and audio outputs report positive finite `duration_seconds`. These describe the stored file, not a requested target. All are metadata on `outputs[]`, not on signed URLs.

Terminal `usage` includes the relevant profile measure, including zero when no primary output succeeded. `image_count` counts successful primary image outputs. `video_seconds` sums the actual durations of successful primary video outputs. `audio_seconds` sums actual durations of successful primary audio outputs. Attachments such as stems, posters, subtitles and a video container's embedded soundtrack are not double-counted. These measures describe generated media and do not define price, provider charges or refunds.

A terminal `partial` Generation keeps successful indexes and reports every failed index through `item_errors`. Media type does not change the P02 state machine or retry rules.

## Profiles

- [Image generation and editing](image.md)
- [Video generation and editing](video.md)
- [Music generation](music.md)
- [Speech synthesis](speech.md)
- [Sound effects](sound-effects.md)

## Design references

These official API documents illustrate why roles, task state and constraints are capability-specific. OMGP uses one Generation lifecycle and explicit media roles rather than copying any provider's endpoint shape.

- [OpenAI image generation](https://developers.openai.com/api/docs/guides/image-generation) documents generating one or multiple images.
- [Alibaba Cloud Wan video generation](https://help.aliyun.com/zh/model-studio/wan3-video-generation-api-reference) documents asynchronous task IDs, role-tagged frames and bounded reference inputs.
- [Volcengine Seedance task API](https://docs.volcengine.com/docs/ark/create-video-generation-task-api?lang=zh) documents task lookup and mutually exclusive video conditioning modes.
- [ElevenLabs music composition](https://elevenlabs.io/docs/api-reference/music/compose), [text-to-sound effects](https://elevenlabs.io/docs/api-reference/text-to-sound-effects/convert) and [text-to-speech](https://elevenlabs.io/docs/api-reference/text-to-speech/convert) document distinct text, duration, voice and format inputs.

These are design references, not OMGP conformance claims.
