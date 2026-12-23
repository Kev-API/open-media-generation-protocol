# Integration guides

Start with [Quickstart](quickstart.md), then open the guide for the selected operation. The guides explain call decisions. [OpenAPI 3.1](../specification/v0.1/openapi/openapi.yaml) defines the HTTP surface. The [JSON Schemas](../specification/v0.1/openapi/schemas/resources.schema.json) define stable resources. A model's live `request_schema` remains authoritative for its inputs and parameters.

| Task | Guide | Operations |
|---|---|---|
| Submit and recover a request | [Quickstart](quickstart.md) | All |
| Create or edit an image | [Images](images.md) | `image.generate`, `image.edit` |
| Create or edit a video | [Video](video.md) | `video.generate`, `video.edit` |
| Compose music, synthesize speech or create effects | [Audio](audio.md) | `music.generate`, `speech.synthesize`, `audio.generate` |
| Poll, inspect outputs and recover a lost response | [Track and recover](track-and-recover.md) | All |
| Stream updates or receive completion notices | [Events and webhooks](events-and-webhooks.md) | Optional features |

The repository is a protocol draft. Example model IDs are fictional and do not establish provider support.
