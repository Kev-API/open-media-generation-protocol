# Core protocol · v0.1.0

[First request](../../README.md) · [中文导读](overview.zh-CN.md) · [Review cases](review.md)

A **Generation** records one accepted intent. An **Asset** identifies a file, even when its download URL changes. An **event** tells a client which revision to read. Realtime sessions with continuing input are outside this version.

This document defines the OMGP 0.1.0 contract. The English core pages define the contract. **MUST**, **SHOULD** and **MAY** follow [BCP 14](https://www.rfc-editor.org/rfc/rfc8174). Examples and translations illustrate the rules.

## Find a rule

| Question | Read |
|---|---|
| Can a model use these inputs? | [Capabilities and admission](capabilities.md), [media profiles](media/overview.md) |
| What do I send and when do I get 200 or 202? | [Generations and waiting](generations.md) |
| The connection dropped before I saw an ID. What now? | [Recovery and idempotency](idempotency.md) |
| Can cancellation race with completion? | [Lifecycle and outcomes](lifecycle.md) |
| Which files can I reuse? | [Assets](assets.md) |
| Should I retry this error? | [Errors](errors.md) |
| Can I reconnect a status stream? | [Events and SSE](events.md) |
| How do I confirm a callback? | [Webhooks](webhooks.md) |
| Why are decisions made this way? | [Decision record](decisions.md) |
| Which races should an implementation pass? | [Review cases](review.md) |

## Resource map

```text
Provider origin
├── POST /v1/generations             create one Generation
├── GET  /v1/generations/{id}        read the authoritative state
├── GET  /v1/generations             list owned generations
├── GET  /v1/generations/by-key      recover a lost creation response
├── POST /v1/generations/{id}/cancel request cancellation when supported
├── GET  /v1/generations/{id}/events subscribe to replayable SSE when supported
├── GET  /v1/models/{id}/capabilities discover allowed input and parameters
├── POST /v1/assets                  upload input when supported
├── GET  /v1/assets/{id}             read authorized metadata
├── GET  /v1/assets/{id}/content     read authorized media bytes
└── /v1/webhook-destinations         optional registered completion notices
```

## HTTP contract

Use an HTTPS provider origin. Paths include `/v1`. Every client API request MUST send `Authorization: Bearer <token>` and `OMGP-Version: v0.1.0`. Never send these credentials to a media URL or webhook. Servers MUST authenticate and authorize each operation, including replays, reads and asset reuse. The provider assigns credentials a stable project and principal. Token rotation must preserve that identity for retries.

A missing or unsupported version returns `400 unsupported_version`. Every response under a supported version MUST echo `OMGP-Version`. This header pins the contract independently of the route prefix. Clients MUST tolerate additional response properties. Breaking changes, including new terminal states or changed defaults, require a new version. Servers MUST keep accepted jobs readable under their original contract throughout retention.

Control messages use UTF-8 `application/json` objects. Reject duplicate keys, invalid JSON and unknown envelope fields with `400 invalid_request`. For new submissions, invalid fields inside `input` or `parameters` follow [operation validation](capabilities.md#validate-a-new-submission). Optional fields are omitted unless explicitly nullable. Use case-sensitive strings, RFC 3339 UTC timestamps ending in `Z`, and nonnegative integer seconds for durations unless specified. Asset bytes, SSE and callback media types have separate rules.

All client API responses MUST carry a unique `X-Request-ID` per HTTP attempt and `Cache-Control: private, no-store`. Resource IDs are opaque, case-sensitive, URL-safe strings. Generation IDs start with `gen_`, asset IDs with `asset_`. Providers MUST never recycle IDs. Percent-encode model IDs as one path segment.

## Required and optional features

Every implementation MUST provide capability discovery, creation, polling, lookup by key, listing, asset metadata and content. Support for direct upload, cancellation, SSE and webhooks is advertised per [capabilities](capabilities.md). Polling remains available when notifications are enabled. Authentication setup, model catalogs, storage infrastructure and prices belong to each provider.

Monetary pricing, invoicing and refunds are not portable protocol fields. A provider that charges per model call MUST correlate reservation and final settlement to the generation and apply settlement at most once. An admission-time funding rejection returns `402 payment_required` and creates no generation. Acceptance, cancellation or execution failure does not imply a refund.
