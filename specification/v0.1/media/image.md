# Image generation and editing

[Media profiles](overview.md) · [Image capabilities](../capabilities.md) · [Partial response](results.md#four-images-one-filtered)

## Choose an operation

| Input role | Type | `image.generate` | `image.edit` |
|---|---|---|---|
| `prompt` | `text` | At most one description | At most one instruction |
| `source_image` | `image` | Excluded | Exactly one original |
| `reference_image` | `image` | Visual guidance if declared | Visual guidance if declared |
| `mask` | `image` | Excluded | At most one region mask if declared |

A new image needs a prompt or supported references. An edit always needs an original. The model declares whether an instruction is required and how many references it accepts. For masked edits the provider specifies the mask channel and polarity. Use matching pixel dimensions unless a transformation is explicitly documented. A reference never becomes an edit source implicitly.

Offer `count`, `width`, `height`, `aspect_ratio`, `output_format` and `seed` only through [capabilities](../capabilities.md#parameter-semantics). Declare valid dimension pairs and whether a ratio may accompany them. Each successful item returns one `image` primary with actual `width_pixels` and `height_pixels`. An optional image `mask_preview` shares its index. Only primary images contribute to `usage.image_count`.

## Generate a group

Valid for [demo-image](../capabilities.md). The same prompt applies to all four results. See the [complete partial response](results.md#four-images-one-filtered).

```json
{
  "model": "demo-image",
  "operation": "image.generate",
  "input": [{"type": "text", "role": "prompt", "text": "A waterfront at different times of day."}],
  "parameters": {"count": 4, "aspect_ratio": "16:9"}
}
```

Invalid for this model. Five exceeds the advertised maximum. Expect `422 invalid_input` at `/parameters/count`.

```json
{
  "model": "demo-image",
  "operation": "image.generate",
  "input": [{"type": "text", "role": "prompt", "text": "A waterfront."}],
  "parameters": {"count": 5}
}
```

## Edit a masked region

Valid for fictional `demo-image-edit`. Its schema allows one source, an optional prompt, an optional mask and `count` of 1. This model edits transparent pixels in an equal-size PNG mask.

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

Invalid because the second source exceeds the maximum. Expect `422 invalid_input` at `/input/1/role`.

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
