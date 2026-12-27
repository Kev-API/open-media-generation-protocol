# Model capabilities and inputs

[Core](overview.md) · [Media profiles](media/overview.md) · [Generation request](generations.md) · [Assets](assets.md)

## GET /v1/models/{id}/capabilities

Return `200` with the requested `model`, its `operations` and a boolean `asset_upload` for direct uploads on this origin. Look up the exact operation before creating a job. This fictional model accepts one prompt and produces one to four images. See [video capability discovery](media/video-capability.md) for mutually exclusive modes.

```json
{
  "model": "demo-image",
  "operations": [
    {
      "operation": "image.generate",
      "input_types": ["text"],
      "request_schema": {
        "$schema": "https://json-schema.org/draft/2020-12/schema",
        "type": "object",
        "properties": {
          "input": {
            "type": "array",
            "minItems": 1,
            "maxItems": 1,
            "items": {
              "type": "object",
              "properties": {
                "type": {"const": "text"},
                "role": {"const": "prompt"},
                "text": {"type": "string", "minLength": 1}
              },
              "required": ["type", "role", "text"],
              "additionalProperties": false
            }
          },
          "parameters": {
            "type": "object",
            "properties": {
              "count": {"type": "integer", "minimum": 1, "maximum": 4, "default": 1},
              "aspect_ratio": {"type": "string", "enum": ["1:1", "16:9"], "default": "1:1"}
            },
            "additionalProperties": false
          }
        },
        "required": ["input"],
        "additionalProperties": false
      },
      "output_roles": [
        {"role": "primary", "type": "image", "min_per_item": 1, "max_per_item": 1}
      ],
      "output_mime_types": {"primary": ["image/png"]},
      "features": ["cancel", "events", "webhook"]
    }
  ],
  "asset_upload": true
}
```

## Read an operation

`operations` is nonempty. Each entry has these fields. The two MIME maps are conditional.

| Field | Contract |
|---|---|
| `operation` | Unique operation name from the [profiles](media/overview.md). |
| `input_types` | Set of all accepted input types across modes, encoded as a nonempty array without duplicates. |
| `request_schema` | Self-contained JSON Schema 2020-12 for the operation-specific request fields. Only local references within the schema are allowed. |
| `output_roles` | One declaration per output role. Each specifies `role`, `type`, `min_per_item` and `max_per_item`. Bounds are integers with `0 ≤ min ≤ max` and `max ≥ 1`. Exactly one `primary` declaration uses both bounds of 1 and the profile's primary type. |
| `input_mime_types`, `output_mime_types` | Each maps declared media roles in its direction to nonempty arrays of allowed MIME types. Entries are mandatory for `file` roles. No entry means no further MIME constraint beyond the media type. |
| `features` | Array of optional features, possibly empty. `cancel`, `events` and `webhook` enable cancellation, SSE and a registered callback respectively. Treat absent features as unsupported. Ignore unknown feature names. |

Bounds apply to each successful item. `min_per_item: 0` makes an attachment optional. For `max_per_item > 1` every occurrence needs a distinct [label](assets.md#output-references), even when only one file is available.

## Validate a new submission

1. Authenticate and resolve [key identity](idempotency.md) using the original submission before consulting mutable model constraints. An authorized replay uses the accepted definition even after a catalog change.
2. Check the [creation envelope](generations.md). Unknown top-level fields return `400 invalid_request`. For a new request project only `input` and, if present, `parameters` into the selected `request_schema`. Do not inject a missing object or coerce types. An operation outside the model's capabilities returns `422 unsupported_feature`.
3. Validate the projected object with unknown fields disallowed. The schema MUST require a nonempty ordered `input` and describe legal roles, counts, alternatives, parameter values and dependencies. Reject invalid combinations with `422 invalid_input`, `retryable: false` and a JSON Pointer into the submitted body. Point to the conflicting field when possible or to its containing object or array if a field is missing.
4. JSON Schema `default` is an annotation. After validation the provider resolves advertised defaults once for omitted parameters, including when the entire parameter map is absent. Preserve explicit `false` and `0` when allowed. Effective values MUST also satisfy the operation rules. Freeze the accepted definition, features and resolved defaults with the task. Replays never recalculate them.

## Input objects

| Input | Exact fields |
|---|---|
| Text | `type: text`, profile `role` and nonempty string `text` |
| Media | `type` of `image`, `video`, `audio` or explicitly declared `file`, profile `role` and exactly one of `asset_id` and absolute HTTPS `url` |

The selected schema determines which sources a role permits. Require a role explicitly even when only one role is available. `asset_upload` concerns file creation only. [Asset reuse](assets.md#reuse-and-expiry) requires fresh authorization. A provider-specific `file` input must declare its role and MIME types. Extensions cannot replace a standard typed role.

Check known metadata such as mask dimensions before admission. Describe byte-dependent rules in the schema's `description` when they depend on data outside JSON. For remote inputs validate the URL and permitted destination before fetching, bound acquisition time and size, check actual content type and pin the accepted bytes for execution. Never forward provider credentials. A later acquisition or decoding failure follows [execution errors](errors.md#execution-errors). Never discard a conflicting input or substitute another operation.

## Parameter semantics

| Parameter, when offered | Value |
|---|---|
| `count` | Positive integer result count, default 1. |
| `duration_seconds` | Positive numeric target in seconds. A model declares accepted values, precision and any rounding. Read actual duration from each output. |
| `width`, `height` | Positive integer pixel dimensions. |
| `aspect_ratio` | Width to height, expressed as two positive integers separated by `:`. |
| `output_format` | Declared format string from the model's enum. Read the returned asset's `mime_type` when decoding. |
| `seed` | Integer random seed from the advertised range. It provides no cross-model reproducibility guarantee. |

Other parameters are model-specific. Publish units, defaults, ranges and exclusions in the schema. Capabilities may narrow a profile. They MUST NOT redefine a standard role, change its unit or relax a required constraint.
