# Video operations

| Operation | Required source | Common optional inputs |
|---|---|---|
| `video.generate` | A declared generation mode | Prompt, first/last frames, reference images, video or audio |
| `video.edit` | Exactly one `video/source_video` | Prompt and only the extra roles declared by that model |

Video generation modes are model-specific. A model may accept text only, frame pairs or references and may exclude combinations across modes. Preserve each role and the order of references. A `last_frame` does not replace `first_frame`. For large inputs, use the advertised asset upload flow and pass the returned authorized `asset_id`.

Inspect `output_roles` before relying on attachments. One result item may contain a primary video plus a soundtrack, frames or subtitle files. Group them by `index`; only the primary video contributes to `usage.video_seconds`. The [mixed result example](../specification/v0.1/examples/generations/mixed-video-files.json) demonstrates this grouping.

Use [video generation](../specification/v0.1/examples/videos/generate.json), [video editing](../specification/v0.1/examples/videos/edit.json) and the [rejected video cases](../specification/v0.1/examples/rejected/). The [video profile](../specification/v0.1/media/video.md) describes common roles and units.
