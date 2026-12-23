# Design decisions · v0.1.0-draft

This page records where the draft adopts established behavior and where it defines additional interoperability rules. References describe the source’s behavior; they do not imply endorsement of OMGP.

| Topic | Decision | Reference and reason |
|---|---|---|
| Async and sync waiting | One durable generation. Async by default. `Prefer: wait=N` waits on the same job for a bounded time and returns it when still active. Cap the v0.1 draft at 120 seconds. | [RFC 7240 §4.3](https://www.rfc-editor.org/rfc/rfc7240#section-4.3) defines `wait` as a maximum processing wait and permits asynchronous acceptance. [Replicate](https://replicate.com/docs/topics/predictions/create-a-prediction) demonstrates default async with optional wait. |
| Stable resource | A generation has get, list, optional cancel and optional wait. Resource state survives disconnects and workers. | [Google AIP-151](https://google.aip.dev/151) describes long-running operation resources, get, list, cancel and bounded wait. |
| Request identity | Canonicalize request JSON, scope its idempotency key to an authenticated project principal, and durably bind the task and dispatch intent before acknowledgement. A separate read recovers an unknown POST response. | [Google AIP-155](https://google.aip.dev/155) describes stable request identity so retries do not act twice. The separate recovery read handles a POST whose response and resource ID were both lost. |
| Error format | HTTP errors use RFC 9457 Problem Details with stable extensions. Task and item errors use a problem detail independent of HTTP transport. | [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html) standardizes HTTP problem details. |
| Revision stream | Polling is mandatory. Optional SSE identifies the current representation by monotonic revision; clients can reconnect and reconcile. | [CloudEvents](https://github.com/cloudevents/spec) provides event identity and context. SSE event IDs support replay position. |
| Callback authenticity | Registered HTTPS destination, HMAC of message ID, attempt timestamp and exact body; duplicate-safe retry. No arbitrary per-task callback URL. | [Standard Webhooks](https://github.com/standard-webhooks/standard-webhooks) specifies signed webhook deliveries, timestamps, stable IDs, retries and receiver deduplication. |
| Provider jobs | Durable customer idempotency does not prove an upstream invocation ran once. Ambiguous external side effects require reconciliation. | Network responses cannot establish whether a disconnected remote provider executed a request. Never claim exactly-once model execution unless the provider supports it. |
| Media capability and units | Use standard operation IDs, explicit role-tagged inputs, one JSON Schema 2020-12 operation schema and declared output roles. Measure successful primary output images and seconds separately from billing. | Official API references show provider-specific roles, mutually exclusive conditioning modes, async tasks and different units. See the [media profile references](media/overview.md#design-references). |

## Draft compatibility

These profiles revise an unreleased draft. The five categories share one task lifecycle and use operation-specific schemas for input validation. Clients that sent untagged text must now send an explicit `role`. Replace the former flat parameter map in capability responses with `request_schema` and `output_roles` to express cross-field dependencies. Use `duration_seconds` and `output_format` in requests. Terminal results include `usage` and typed measurements. Keep the original body when recovering an existing submission. Never rewrite a saved request in place.

## Deliberate boundary

The protocol standardizes observable resource and transport behavior. It does not mandate a queue product, database, billing unit, cancellation mechanism, model names, URL host, file-retention interval, pricing, refund policy or regional placement. These are provider policy and capability. Provider documentation MUST make user-visible cost and retention behavior explicit.

The service MUST commit a terminal usage and settlement decision at most once. A replay MUST NOT create a new charge. Monetary amounts, reservations and cancellation fees are not implied by `usage` and remain provider-specific. Providers SHOULD expose a billing record keyed by generation for disputes.

Asset file retention, generation history and a temporary URL’s authorization lifetime are independent. Expired media never rewrites the final generation outcome.
