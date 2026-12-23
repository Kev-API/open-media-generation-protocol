# Model capabilities and inputs

[Core](overview.md) · [Media profiles](media/overview.md) · [Generation request](generations.md) · [Assets](assets.md)

## GET /v1/models/{id}/capabilities

Return `200` with the selected model ID, supported operations and provider upload support. Clients MUST inspect the selected operation before submitting. Providers MUST validate again at admission and freeze the accepted operation, schema version and resolved defaults on the Generation.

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
              "count": {"type": "integer", "minimum": 1, "maximum": 4, "default": 1}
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
      "features": ["cancel", "events", "webhook"]
    }
  ],
  "asset_upload": true
}
```

- `operations` is nonempty with unique `operation` values. Each entry requires `operation`, `input_types`, `request_schema`, `output_roles` and `features`.
- `input_types` is a quick summary and MUST equal the union of the `type` values accepted by `request_schema.properties.input`.
- `request_schema` is JSON Schema 2020-12 for an object containing exactly `input` and optional `parameters`. It is authoritative for role counts, alternatives, mutual exclusions, parameter values and input-to-parameter dependencies. It MUST include `input`. A schema default is applied by the server only on first admission. On a new request the server validates this schema before accepting. An existing idempotency key is compared before mutable model validation, as defined by [idempotency](idempotency.md).
- Each item in `input` requires an operation-defined `role`. Text items use `type: text` and nonempty `text`. Image, video and audio items use exactly one of `asset_id` or an absolute HTTPS `url`. The role tables and semantic constraints are defined by the [media profiles](media/overview.md).
- `output_roles` declares the allowed `role` and `type` pairs. Each item requires integer `min_per_item` and `max_per_item` values, with `max_per_item` greater than or equal to the minimum. The `primary` role has `min_per_item: 1` and `max_per_item: 1`. A repeated role requires a unique `label` on each matching output. The provider MUST return only declared roles and types.
- `features` lists optional capabilities. `cancel` allows a cancellation request, `events` enables SSE and `webhook` enables a registered destination. An absent feature is unavailable. Ignore unknown feature names. `asset_upload` is a required boolean for direct uploads on the provider origin.

Unknown top-level Generation fields return `400 invalid_request`. A malformed or unsupported input role, type combination, role count or parameter combination returns `422 invalid_input` with a JSON Pointer. Providers MUST NOT silently drop a role, apply an undeclared default or change a model.

## Input objects

| Input | Required content | Optional |
|---|---|---|
| Text | `type: text`, nonempty `role` and nonempty string `text` | None in v0.1 |
| Media | `type` of `image`, `video`, `audio` or schema-declared `file`, nonempty `role` and exactly one of `asset_id` or absolute HTTPS `url` | None in v0.1 |

The operation schema sets exact roles, counts and combinations. Preserve input order. HTTPS inputs require explicit provider support, controlled retrieval and a URL that remains accessible during acquisition. An input type alone does not establish that two roles can be combined.

## Parameter semantics

- `count`, when advertised, is a positive integer number of result items, defaulting to 1. It is never a number of attachments.
- `duration_seconds`, when advertised, is a positive numeric target in seconds. Actual duration is returned on the stored output and may differ within the declared model behavior.
- `width` and `height`, when advertised, are positive output pixel dimensions.
- `output_format`, when advertised, is selected from the declared enum. The stored output's `mime_type` is authoritative.
- Other parameters are model-specific. Their units, defaults, ranges and combinations MUST appear in the schema. Preserve an explicit `false` or `0`.

A capability change MUST NOT rewrite an existing Generation or prevent an authorized [replay](idempotency.md). Breaking profile semantics require a new protocol version.
