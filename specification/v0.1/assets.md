# Asset identity and access

[Core](overview.md) · [Inputs](capabilities.md) · [Result items](lifecycle.md#outcome-rules)

Use the stable asset ID for reuse. Files, download authorizations and task history have separate lifetimes.

## Output references

Each entry in `outputs` requires `id`, `index`, `type`, `role` and `mime_type`. The ID names the asset. `index` is the zero-based result item. `type` is `image`, `video`, `audio` or `file`. The nonempty `role` identifies its use, such as `primary`, `last_frame` or `subtitle`. `mime_type` is the actual stored media type. Require a nonempty stable `label` for every `stem` and every role declared with `max_per_item > 1`. Labels are unique within each result item and optional for other roles.

Order entries by index, primary first, then by role, label and ID. Multiple files can represent one result item. The [media profiles](media/overview.md) define actual `width_pixels`, `height_pixels` and `duration_seconds` fields and their units. If a provider includes a temporary HTTPS `url`, it MUST also include `url_expires_at`. Either both fields are present or both are omitted. These are read-time access details. Reissuing or omitting them never changes the generation revision.

## Operations

| Request | Successful result |
|---|---|
| `POST /v1/assets` | Optional upload of one raw file with its actual media type as `Content-Type`. Return `201`, `Location: /v1/assets/{id}` and metadata after validation and storage. |
| `GET /v1/assets/{id}` | `200` with authorized metadata and optional fresh download authorization. |
| `GET /v1/assets/{id}/content` | `200` with file bytes and actual `Content-Type`. The authenticated path works independently of any temporary URL. |

Uploads are separate from paid generation. A repeated upload can create another file, so clients SHOULD reconcile an interrupted upload before repeating it. Reject unsupported upload features, types and oversized bodies before publication. Providers publish upload limits. They MUST NOT advertise a file as ready until retrievable.

## Metadata example

```json
{
  "id": "asset_1",
  "object": "asset",
  "type": "image",
  "mime_type": "image/png",
  "width_pixels": 1024,
  "height_pixels": 1024,
  "size_bytes": 2048,
  "created_at": "2026-12-23T08:00:04Z",
  "expires_at": "2026-12-30T08:00:04Z",
  "url": "https://media.example.com/preview/asset_1",
  "url_expires_at": "2026-12-23T08:15:04Z"
}
```

Require `id`, `object` of `asset`, `type`, `mime_type`, `size_bytes`, `created_at` and `expires_at`. Images also require `width_pixels` and `height_pixels`. Video and audio require `duration_seconds`. These measurements match the [output references](media/overview.md#read-results-by-item) for the same asset. File attachments need no dimensions or duration. The URL pair is optional. `size_bytes` is a nonnegative integer. `expires_at` is an absolute timestamp or null when no automatic expiry is scheduled. A temporary URL MUST expire no later than its file. Omit expired URLs. A metadata read MUST NOT extend file retention.

## Reuse and expiry

- Resolve an input `asset_id` under the caller’s authority. Validate ownership, type, access and availability before accepting the generation. A URL alone conveys no ownership.
- Pin or copy accepted asset inputs for execution. Internal retention for an active job MUST NOT extend public access or allow a new use after expiry.
- When a URL expires, re-read metadata or request content. When a file expires, stop issuing URLs, deny content and reject new reuse with `410 asset_expired` for a known, authorized expired asset. Unknown, purged or inaccessible IDs return `404 not_found`.
- Keep the original generation outcome and asset references even when files expire. Neither event causes regeneration or a new charge. Never share provider credentials with a download host.
