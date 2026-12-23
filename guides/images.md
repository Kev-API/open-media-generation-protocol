# Image operations

| Operation | Required source | Typical result |
|---|---|---|
| `image.generate` | One `text/prompt` input | One to the model-declared number of primary images |
| `image.edit` | Exactly one `image/source_image` | One primary image; optional mask only when declared |

Read the selected model's capability before choosing roles, MIME types, `count`, aspect ratio or dimensions. `image.edit` does not imply that a model accepts masks. `count` limits requested result items, and each successful item has one primary image. A filtered item keeps its original index in `item_errors`.

The [valid generation example](../specification/v0.1/examples/images/generate.json) and [valid edit example](../specification/v0.1/examples/images/edit.json) are OpenAPI Example Objects. Rejected requests are in [image examples](../specification/v0.1/examples/rejected/). A [partial batch response](../specification/v0.1/examples/generations/partial-image-batch.json) shows how to preserve successful outputs.

The generated image count is reported as `usage.image_count`. Do not count auxiliary attachments as images. See the [image profile](../specification/v0.1/media/image.md) for shared role and result rules.
