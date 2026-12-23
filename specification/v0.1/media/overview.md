# Media profiles · v0.1.0-draft

[Core](../overview.md) · [中文速查](overview.zh-CN.md) · [Capability response](../capabilities.md) · [Worked results](results.md)

All seven operations use `POST /v1/generations`. Each profile defines what a role or unit means. A model can offer a subset of the profile. Read the selected operation before submitting.

## Choose a profile

| Goal | Operation | Primary type | Terminal measure |
|---|---|---|---|
| [Create or edit images](image.md) | `image.generate`, `image.edit` | `image` | `usage.image_count` |
| [Generate or edit video](video.md) | `video.generate`, `video.edit` | `video` | `usage.video_seconds` |
| [Compose music](music.md) | `music.generate` | `audio` | `usage.audio_seconds` |
| [Read a script](speech.md) | `speech.synthesize` | `audio` | `usage.audio_seconds` |
| [Create a sound effect](sound-effects.md) | `audio.generate` | `audio` | `usage.audio_seconds` |

The three audio operations all use `type: audio`. Select by intent. This draft covers finite jobs. Transcription, separation jobs, dubbing, realtime sessions, 3D and video-to-music are outside these profiles.

## Build one request

1. Read [model capabilities](../capabilities.md). Match `operation` exactly. Inspect `output_roles` and `output_mime_types` if an attachment or file format matters. A minimum of zero permits omission.
2. Build the ordered `input` array. Every item MUST specify `type` and a case-sensitive `role`. Text requires a nonempty `text`. A media source supplies exactly one of `asset_id` and an absolute HTTPS `url` accepted by the model. Check `input_mime_types`. Each role names one type within its operation and direction.
3. Validate only `input` and any supplied `parameters` against `request_schema`. `input_types` summarizes types across modes. It cannot establish that two roles work together. See [frame and reference modes](video-capability.md).
4. Submit the [complete request](../generations.md) with its own key. One ordered set of inputs applies to all requested results. `parameters.count` selects a positive integer number of results when supported. Omitting it yields one. If unsupported, omit it even for one result.

The server checks new submissions independently. Unsupported combinations fail before acceptance with `422 invalid_input` and a pointer into the original request. A rejection creates no Generation, dispatch or settlement. An existing key follows [replay precedence](../idempotency.md). A failure discovered while reading media after admission follows [execution error rules](../errors.md#execution-errors).

## Read results by item

```mermaid
flowchart LR
  A[Terminal Generation] --> B[Group outputs by index]
  B --> C[Select one primary per successful item]
  B --> D[Keep attachments with that item]
  A --> E[Read failed indexes from item_errors]
  C --> F[Count images or sum measured seconds]
```

- For `count=n`, indexes run from `0` to `n-1`. Each successful item MUST contain exactly one `primary` of the profile's type and satisfy the frozen output declarations. Attachments share the same index. A repeated role requires stable labels as defined by [output references](../assets.md#output-references).
- Validate outputs before committing success. If a primary or required attachment is missing, unusable or violates its declaration, mark that item `invalid_output`. Omit its files from `outputs`. A missing optional attachment leaves the primary successful. Never silently turn another file into a primary.
- Every index of `succeeded` or `partial` occurs in exactly one group, successful or failed. Preserve original indexes across failures. `partial` requires `item_errors` sorted by index. See the [four-image example](results.md#four-images-one-filtered) and [lifecycle](../lifecycle.md#outcome-rules) for other outcomes.
- Each image, including a poster, reports positive integer `width_pixels` and `height_pixels`. Every video or audio file reports its own positive finite `duration_seconds`. Fractional seconds are allowed. Use stored media metadata, even if a target was supplied. File attachments carry their actual MIME type.

## Measure delivered media

Providers MUST return `usage` with the applicable measure on every terminal Generation in these profiles. Omit it while active. Count successful primary images or sum the reported durations of successful primary videos or audio tracks using decimal arithmetic without rounding individual items. The applicable measure is zero on `failed` and `cancelled`. Do not count attachments, including separate soundtracks or stems. A later asset expiry leaves these measurements unchanged. Providers document charges and refunds separately.

## Design references

Provider APIs informed these choices. None of the references establishes OMGP support.

- [OpenAI images](https://developers.openai.com/api/docs/guides/image-generation) supports multiple images from one request.
- [Alibaba Cloud Wan](https://help.aliyun.com/zh/model-studio/wan3-video-generation-api-reference) distinguishes ordered frame and reference inputs. [Volcengine Seedance](https://docs.volcengine.com/docs/ark/create-video-generation-task-api?lang=zh) illustrates model-dependent exclusions between modes.
- ElevenLabs documents [music duration in milliseconds](https://elevenlabs.io/docs/api-reference/music/compose), [sound effects in seconds](https://elevenlabs.io/docs/api-reference/text-to-sound-effects/convert) and [speech by voice ID](https://elevenlabs.io/docs/api-reference/text-to-speech/convert). OMGP expresses media durations in seconds across profiles.
