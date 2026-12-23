# Discover video input modes

[Model capabilities](../capabilities.md) · [Video requests](video.md) · [Mixed results](results.md#one-video-four-files)

`GET /v1/models/demo-video/capabilities` returns this fictional declaration. Its restrictions are local to `demo-video`. The provider accepts only authorized asset IDs for images. The model accepts each mode below in any input order.

| Mode | Required | Optional | Excludes |
|---|---|---|---|
| Text | One prompt | — | Images |
| Frames | One first frame | One prompt and one last frame | References |
| References | One or two reference images | One prompt | First and last frames |

```json
{
  "model": "demo-video",
  "asset_upload": true,
  "operations": [{
    "operation": "video.generate",
    "features": ["cancel", "events", "webhook"],
    "input_types": ["text", "image"],
    "input_mime_types": {
      "first_frame": ["image/png", "image/jpeg"],
      "last_frame": ["image/png", "image/jpeg"],
      "reference_image": ["image/png", "image/jpeg"]
    },
    "request_schema": {
      "$schema": "https://json-schema.org/draft/2020-12/schema",
      "type": "object",
      "required": ["input"],
      "additionalProperties": false,
      "$defs": {
        "prompt": {
          "type": "object",
          "required": ["type", "role", "text"],
          "properties": {
            "type": {"const": "text"},
            "role": {"const": "prompt"},
            "text": {"type": "string", "minLength": 1}
          },
          "additionalProperties": false
        },
        "image": {
          "type": "object",
          "required": ["type", "role", "asset_id"],
          "properties": {
            "type": {"const": "image"},
            "role": {"enum": ["first_frame", "last_frame", "reference_image"]},
            "asset_id": {"type": "string", "pattern": "^asset_[A-Za-z0-9._~-]+$"}
          },
          "additionalProperties": false
        },
        "first": {"type": "object", "properties": {"role": {"const": "first_frame"}}},
        "last": {"type": "object", "properties": {"role": {"const": "last_frame"}}},
        "reference": {"type": "object", "properties": {"role": {"const": "reference_image"}}}
      },
      "properties": {
        "input": {
          "type": "array", "minItems": 1, "maxItems": 3,
          "items": {"oneOf": [{"$ref": "#/$defs/prompt"}, {"$ref": "#/$defs/image"}]},
          "contains": {"$ref": "#/$defs/prompt"}, "minContains": 0, "maxContains": 1,
          "oneOf": [
            {"maxItems": 1, "contains": {"$ref": "#/$defs/prompt"}},
            {
              "contains": {"$ref": "#/$defs/first"}, "minContains": 1, "maxContains": 1,
              "allOf": [
                {"contains": {"$ref": "#/$defs/last"}, "minContains": 0, "maxContains": 1},
                {"not": {"contains": {"$ref": "#/$defs/reference"}}}
              ]
            },
            {
              "contains": {"$ref": "#/$defs/reference"}, "minContains": 1, "maxContains": 2,
              "not": {"anyOf": [
                {"contains": {"$ref": "#/$defs/first"}},
                {"contains": {"$ref": "#/$defs/last"}}
              ]}
            }
          ]
        },
        "parameters": {
          "type": "object",
          "properties": {
            "duration_seconds": {"type": "integer", "enum": [5, 10], "default": 5},
            "resolution": {"type": "string", "enum": ["720p", "1080p"], "default": "1080p"}
          },
          "additionalProperties": false
        }
      }
    },
    "output_roles": [
      {"role": "primary", "type": "video", "min_per_item": 1, "max_per_item": 1},
      {"role": "last_frame", "type": "image", "min_per_item": 0, "max_per_item": 1},
      {"role": "audio_track", "type": "audio", "min_per_item": 0, "max_per_item": 1},
      {"role": "subtitle", "type": "file", "min_per_item": 0, "max_per_item": 1}
    ],
    "output_mime_types": {
      "primary": ["video/mp4"],
      "last_frame": ["image/png"],
      "audio_track": ["audio/mpeg"],
      "subtitle": ["text/vtt"]
    }
  }]
}
```

Pass just the submitted `input` and optional `parameters` to the schema. Each array entry has a required role, so `contains` can count entries by role. Reordering elements preserves mode validity but can change the request identity and the order of references. For example, an image tagged `reference_image` cannot substitute for `first_frame` in a frame pair.

This example offers no `count` parameter. A request produces one result item, with up to four files. The bounds on each output role tell the client which files it can depend on.
