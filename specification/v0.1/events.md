# Revision events and SSE

[Core](overview.md) · [Lifecycle](lifecycle.md) · [Webhooks](webhooks.md)

Polling is mandatory. Events reduce latency and do not replace resource reads. There is exactly one task lifecycle: a client acts on the highest authorized revision seen.

## GET /v1/generations/{id}/events

SSE is optional. Advertise `events` on the model only when supported. Authenticate and authorize using the same headers as other reads. Send `Accept: text/event-stream`. Browser clients that cannot set `Authorization` on native `EventSource` can use `fetch` streaming. Never put bearer tokens in the URL.

- `Last-Event-ID` accepts the last observed decimal generation revision. It is an acknowledgement position, not authorization. A malformed or future revision returns `400 invalid_event_cursor` before the stream starts.
- For every committed change after that cursor send a `generation.updated` CloudEvent. The SSE `id` is the decimal `revision`. Include the complete generation snapshot.
- A new subscriber with no cursor receives one `generation.snapshot` event at current revision, including terminal state. Its SSE ID is that revision. A `generation.reset` snapshot uses the same rule.
- Send heartbeats at most every 30 seconds. On disconnect clients reconnect with the last event ID or poll the generation.
- A change event MUST be idempotent by generation ID and revision. Duplicate and replayed events are normal. Never advance a resource from a lower revision.
- Providers MUST retain a replay window of at least 24 hours after terminal commit. If the cursor predates retention, emit `generation.reset` with the current full snapshot, then continue from its revision.
- A terminal generation receives no more generation revisions. Asset URL refresh and expiry do not emit a generation event.

## Message

```text
id: 2
event: generation.updated
data: {"specversion":"1.0","id":"evt_1","source":"omgp://provider/project_1","type":"generation.updated","subject":"generations/gen_1","time":"2026-12-23T08:00:01Z","datacontenttype":"application/json","data":{"revision":2,"generation":{"id":"gen_1","object":"generation","model":"demo-image","operation":"image.generate","status":"running","revision":2,"created_at":"2026-12-23T08:00:00Z","updated_at":"2026-12-23T08:00:01Z","deadline_at":"2026-12-23T08:30:00Z","outputs":[]}}}

```

Use `event: generation.snapshot` and `event: generation.reset` only with their respective snapshot type. Validate event type and inner resource identity. Disconnect and malformed stream handling MUST fall back to polling.
