# Verified completion webhooks

[Core](overview.md) · [Events](events.md) · [Bounded wait](generations.md#choose-a-wait-budget)

A webhook is an at-least-once notice that a Generation reached a terminal state. Emit one logical `generation.completed` event for its committed terminal revision, then retry that same event as needed. An authorized GET of the Generation is authoritative. Polling remains mandatory and is always available. Notifications never authorize media reads.

## Register a destination

Callbacks are optional. An implementation that advertises `webhook` MUST provide these operations.

| Request | Result |
|---|---|
| `POST /v1/webhook-destinations` | Accept `{"url":"https://callbacks.example.com/omgp"}`. Return `201` with a pending destination and a new 256-bit secret exactly once. |
| `GET /v1/webhook-destinations?limit=20` | Paginated `200` list of the caller’s destinations. |
| `GET /v1/webhook-destinations/{id}` | `200` metadata and verification status. Never return a secret. |
| `POST /v1/webhook-destinations/{id}/rotate-secret` | Require `Idempotency-Key`. Generate one secret for that key. Replays return the same secret while the binding is retained. Retain the old signing key for 24 hours after challenge activation. |
| `DELETE /v1/webhook-destinations/{id}` | `204`; disable the destination. Repeating is idempotent. |

Keep responses private and non-cacheable. Accept only HTTPS on ports 443 or 8443. Reject URL credentials, fragments, IP literals, loopback, private, link-local, multicast and platform metadata targets. Validate DNS on registration and immediately before each connection to mitigate rebinding. Resolve through a pinned checked address while preserving the HTTPS hostname and certificate verification. Deny redirects and non-2xx challenge replies. Apply network egress controls in addition to application checks.

The OpenAPI contract uses a closed `WebhookDestinationWithSecret` response schema for registration and rotation. Read and list operations use the closed `WebhookDestination` schema, which excludes secrets.

A registration response includes `{"id":"whd_1","status":"pending","secret":"whsec_<base64url>"}`. The secret uses a 32-byte cryptographically secure random value, base64url without padding. Store it encrypted. Never log or include it in list/read responses.

Prove destination control before activation. Registration and key rotation return a one-time secret before sending a challenge. The caller first configures that secret at the receiver, then calls `POST /v1/webhook-destinations/{id}/verify`. Send a signed `webhook.verify` CloudEvent whose data contains a random, single-use `challenge` nonce. Use the same delivery signature headers and signing procedure defined below. The receiver MUST verify the signature before replying within five seconds with `200` and JSON `{"challenge":"<same nonce>"}`. Set a five-minute challenge deadline. A failed or expired check leaves a new destination inactive. During key rotation the old active key continues signing deliveries until this verification succeeds.

For rotation, retain the current key while challenging with the new key. Activate the new key only after the signed challenge succeeds. During the 24-hour overlap after activation, sign deliveries with both keys and keep both `v1` signatures in the header. The receiver MUST accept signatures from both keys during that interval. A failed or expired rotation challenge leaves the old key active. Reverify after URL or owner changes.

Scope a rotation key to the authenticated principal, project, destination and rotation operation. Use the shared 16–128 character `Idempotency-Key` syntax. The service MUST store the encrypted one-time response and return the same secret for a repeated request with the same key. Keep an unverified rotation binding while it remains pending, then retain it for at least 24 hours after activation. A different key while a rotation is pending returns `409 webhook_conflict`. A new rotation is also rejected during the 24-hour previous-key overlap so every prior key remains accepted for its full window. Clients MUST preserve the original key until they receive the response and MUST NOT intentionally recycle keys.

If the first response is lost, retry `POST /rotate-secret` with the same `Idempotency-Key`. The service returns the already-created secret without generating another key. Configure that secret at the receiver, then call `/verify`. This replay is private and non-cacheable.

A Generation references a verified `destination_id`. The URL cannot be supplied per generation. All destination operations are project-scoped, authenticated and audited. Changing a URL requires a new destination and a new proof of control. Disabling a destination stops new events and all further delivery attempts. A provider MUST NOT redirect delivery to a different URL without revalidation and new proof. A configured destination receives one completion event only after the Generation reaches `succeeded`, `partial`, `failed` or `cancelled`.

## Inspect and redeliver

Providers advertising `webhook` MUST expose an authorized delivery view. The view contains event ID, destination ID, attempt count, next attempt time, last HTTP status, last result class, delivery time and audit timestamps. It MUST NOT contain the signed body, webhook secret, prompts, input URLs or media URLs.

| Request | Result |
|---|---|
| `GET /v1/webhook-destinations/{destination_id}/deliveries?limit=20&cursor=...` | Paginated delivery views for the caller's destination |
| `GET /v1/webhook-destinations/{destination_id}/deliveries/{event_id}` | One delivery view |
| `POST /v1/webhook-destinations/{destination_id}/deliveries/{event_id}/redeliver` | Queue the same event for delivery and return `202` with its view |

Redelivery MUST reuse the original event ID, terminal revision and exact body. It MUST NOT create a Generation, change its outcome or perform settlement again. A disabled destination or an actively leased delivery returns a conflict. Repeated redelivery requests coalesce onto the same outbox identity. Delivery inspection and redelivery are project-scoped, authenticated and audited.

## Event envelope and signature

Deliver the terminal revision as one [structured CloudEvent](https://github.com/cloudevents/spec). Its unique `event.id` is stable across retries. Use `type: generation.completed`, `subject: generations/{id}`, `time` for the terminal commit and `source` scoped to the provider project. In `data`, include only `generation_id`, terminal `revision`, terminal `status`, `model` and `operation`. Do not send media, signed URLs, prompts, input URLs, user metadata or billing records. The consumer fetches any authorized details over the API.

```json
{
  "specversion": "1.0",
  "id": "evt_01",
  "source": "omgp://provider/project_1",
  "type": "generation.completed",
  "subject": "generations/gen_1",
  "time": "2026-12-23T08:00:04Z",
  "datacontenttype": "application/json",
  "data": {
    "generation_id": "gen_1",
    "revision": 4,
    "status": "succeeded",
    "model": "demo-image",
    "operation": "image.generate"
  }
}
```

Each HTTP attempt has this form.

```http
POST /customer/callback HTTP/1.1
Content-Type: application/cloudevents+json
webhook-id: evt_01
webhook-timestamp: 1798012800
webhook-signature: v1,<base64-hmac-sha256>
```

Set `webhook-id` to the event ID, stable across retries. The timestamp is the attempt time in Unix seconds and changes on retry. Sign the exact UTF-8 `{id}.{timestamp}.{raw_body}` bytes with HMAC-SHA256 and the decoded webhook key. Encode the signature with standard Base64. Compare signatures in constant time. Reject malformed signatures, duplicate keys in the body and timestamps outside the default 300-second tolerance. Receiver deduplication SHOULD retain event IDs at least as long as the provider retries. A rotation delivery may contain multiple space-separated `v1,<base64>` signatures, one per active key. Accept any valid active signature during the overlap.

The registration challenge uses the same headers and HMAC scheme, with its own stable challenge event ID. The receiver validates the signature and nonce, then echoes that nonce. The sender activates the destination only when the response is timely, successful and exact.

## Delivery guarantees

- Deliver the terminal event at least once. Retries reuse the same event ID, terminal revision and body. Receivers deduplicate by event ID and read the authoritative generation. Repeating a side effect by event ID is forbidden.
- Retry network timeouts, `408`, `425`, `429` and `5xx` with exponential backoff, jitter and `Retry-After` where bounded by policy. Retain and retry for at least 24 hours after event creation.
- Any `2xx` response acknowledges delivery. Do not follow `3xx`. Other `4xx` are permanent and are not retried. A `410` disables the destination, stops future delivery and alerts its owner.
- Keep a safe delivery record with event ID, destination ID, attempt time, result class and request ID. Redelivery sends the same event ID; it never creates a new Generation or settlement. Providers MUST support authorized inspection and manual redelivery through the API or provider console.
- Delivery failure does not change generation state, outcome, assets or usage. If automatic retries expire, keep the resource available for polling and report delivery exhaustion separately.

Do not put callback credentials or complete signed media URLs in delivery logs.

## Delivery management API

Providers offering the API form of delivery management expose the following
versioned operations to authorized owners. A provider offering only a console
must document that limitation. Use the same project and token restrictions as
the destination. Never include bodies, secrets, prompts or media links.

| Method and path | Response |
|---|---|
| GET /v1/webhook-destinations/{id}/deliveries | 200 with data and next_cursor. Use limit 1–100 (default 20) and the returned cursor until null |
| GET /v1/webhook-destinations/{id}/deliveries/{event_id} | 200 with delivery metadata for this destination and event |
| POST /v1/webhook-destinations/{id}/deliveries/{event_id}/redeliver | Empty request body. 202 means scheduled. Read metadata to confirm delivery |

A redelivery retains the event ID, generation revision and payload. Reject an
inactive destination or a currently leased delivery with 409. Do not silently
retry a manual POST after losing the reply. Inspect the delivery first. The
receiver must deduplicate by event ID. The next_at value is a scheduling
timestamp and does not imply a future attempt after delivery or exhaustion.
