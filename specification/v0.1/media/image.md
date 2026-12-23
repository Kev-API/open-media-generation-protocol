# Image generation and editing

[Media profiles](overview.md) · [Request and capability schema](../capabilities.md) · [Asset results](../assets.md)

## Operations

| Operation | Purpose | Required condition |
|---|---|---|
| `image.generate` | Create a new image from text and/or declared visual references | The model schema requires a supported conditioning input. `prompt` text is the default. |
| `image.edit` | Transform an existing image | Exactly one `source_image` image. The schema states whether a prompt is required. |

## Input roles

| Role | Type | Meaning |
|---|---|---|
| `prompt` | `text` | Desired image content or edit instruction. At most one per item. |
| `source_image` | `image` | The image being edited. Exactly one for `image.edit`. |
| `reference_image` | `image` | Visual style, subject or composition reference. Repetition and maximum are model-declared. |
| `mask` | `image` | Optional edit-region mask for `image.edit`. It must match the source image dimensions unless the model advertises another rule. |

Roles are not interchangeable. `image.generate` does not accept `source_image` or `mask` unless its schema explicitly declares them. An edit schema may allow only a subset of the optional roles. A URL and `asset_id` cannot both identify one image.

## Parameters and results

`parameters.count`, `width`, `height`, `aspect_ratio`, `output_format` and `seed` are used only when advertised in `request_schema`. Width and height use pixels. If both an aspect ratio and explicit dimensions are accepted, the schema defines precedence or rejects the combination. Providers must not silently pick a different value for an invalid combination.

Each successful item has one primary `image` output with its actual `width_pixels`, `height_pixels` and MIME type. Additional image outputs such as a mask preview use an advertised non-primary role and the same item index. `usage.image_count` equals the number of successful primary images, not the total number of attachments.

## Examples

Valid edit request for a model that declares these roles and parameters.

```json
{
  "model": "demo-image-edit",
  "operation": "image.edit",
  "input": [
    {"type": "text", "role": "prompt", "text": "Replace the cloudy sky with a clear sunset."},
    {"type": "image", "role": "source_image", "asset_id": "asset_source"},
    {"type": "image", "role": "mask", "asset_id": "asset_mask"}
  ],
  "parameters": {"count": 1}
}
```

Invalid for the same model because `source_image` has a maximum of one.

```json
{
  "model": "demo-image-edit",
  "operation": "image.edit",
  "input": [
    {"type": "image", "role": "source_image", "asset_id": "asset_a"},
    {"type": "image", "role": "source_image", "asset_id": "asset_b"}
  ]
}
```

Reject before admission with `422 invalid_input` and a pointer to the repeated source. No Generation is created.
