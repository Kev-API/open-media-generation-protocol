# Events and webhooks

Polling is always available and remains authoritative. `events` and `webhook` are optional model features. Check the capability response before choosing either path.

## SSE

Call `GET /v1/generations/{id}/events` with `Accept: text/event-stream`. Resume with the last decimal revision in `Last-Event-ID`. Deduplicate by Generation ID and revision, ignore older snapshots, and fall back to polling after disconnects or malformed streams. Use a streaming fetch client when browser `EventSource` cannot attach bearer authorization. Never put credentials in the URL.

## Completion webhook

Register an HTTPS destination, verify its signed challenge, then save the returned destination ID. Put only `webhook.destination_id` in a generation request. Verify every delivery signature against the raw request bytes, reject stale timestamps, and deduplicate by event ID. Treat the callback as a notification. Fetch the authorized Generation to read its authoritative state. Delivery failure does not change task state or output.

The [SSE contract](../specification/v0.1/events.md) and [webhook contract](../specification/v0.1/webhooks.md) define replay, signature and retry behavior. Do not place prompts, media URLs, account data or webhook secrets in callbacks or documentation examples.

## Inspect a missed delivery

Where the [management API](../specification/v0.1/webhooks.md#delivery-management-api)
is available, list deliveries for your destination. Read the event before
requesting manual redelivery. If the acknowledgement is lost, read the same
event again and check the receiving service before requesting another attempt.
Use the stored event ID to prevent duplicate processing. Never create another
generation to recover a notification.
