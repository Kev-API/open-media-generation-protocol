# Changelog

## Unreleased

The working version is `v0.1.0-draft`. No versions have been published.

### Candidate validation

- Added optional Webhook delivery listing, lookup and manual redelivery to OpenAPI, Python and TypeScript. Inspect delivery metadata after an uncertain replay response.
- Pinned standalone image bases and added a CycloneDX inventory for the gateway binary, clients and optional Alpine package database. See the [private rehearsal checklist](docs/v1/engineering/b5-candidate.md).

### Fixed

- Preserve qualified video task IDs across submit, polling and download. Accept an empty error string. Quarantine contradictory references and unparseable receipts.

- Separated webhook destination read responses from create and secret rotation responses so one-time secrets validate without weakening the read schema. Added an explicit verify operation so clients can install the returned secret before the signed challenge.
- Made webhook secret rotation recoverable after a lost response. Replaying the same required `Idempotency-Key` returns the same encrypted one-time secret.

- HTTP compatibility polling now respects Retry-After in seconds from acceptance. It preserves the generation ID on budget exhaustion and can follow long-running jobs.

### Added

- MiniMax V2 asynchronous text-to-video adapter with profile checks, receipt matching and private result acquisition. The draft includes webhook delivery inspection and replay for supporting hosts.

- Independent consumer, installable SDK package checks, revision helpers, module CI, compiled dependency notices and draft upgrade guidance.

- Cross-family image and video interoperability drill with controlled responses, original asset reuse and recovery across worker restarts.

- Generated Python and TypeScript HTTP routes and resource types, with explicit recovery and bounded wait helpers.

- Standalone API and worker binaries, container build and opt-in Compose deployment with a local default provider.

- Shared execution engine, PostgreSQL queue, private assets, completion outbox and revision replay. HTTP webhooks are disabled in the default host.

- Offline-tested Wan image and video profiles with role-specific first-frame validation.

- OpenAI-compatible image and video adapters, scoped HTTPS acquisition and offline response fixtures.

- Experimental Go core with versioned model profiles, seven operation validators and an offline provider contract harness.

- Static contract tests, strict JSON Schema 2020-12 validation, local and configurable HTTP compatibility checks, incompatible control fixtures, GitHub Actions and protocol version/release policy.
- A zero dependency in-memory simulator with capability discovery, asynchronous Generation lifecycle, idempotency recovery, Asset upload/download, cancellation and one-shot SSE snapshots.
- Runnable cURL, Python 3 and Node 22 TypeScript examples plus `scripts/run-local.sh` for an offline end-to-end flow.
- OpenAPI 3.1 HTTP contract and JSON Schema 2020-12 definitions for stable resources, plus seven operation-specific request schemas and valid or rejected examples.
- Scenario guides for quickstart, image, video, audio, recovery, SSE and webhook integrations. Agent documentation now links to the machine-readable contract and grouped examples.
- English and Simplified Chinese walkthroughs covering submission, status lookup and asset download.
- An integration overview and a Markdown index for AI agents.
- Contribution guidelines, repository conventions, private reporting guidance and the Apache 2.0 license.
- P02 core draft covering Generation and Asset resources, lifecycle, partial outcomes, RFC 9457 errors, RFC 7240 bounded waits, JCS idempotency, cancellation, SSE and verified webhooks.
- A decision record, Chinese contract guide and required concurrency review cases.
- Five [media profiles](specification/v0.1/media/overview.md) with accepted and rejected requests for seven operations, plus complete [partial and multi-file results](specification/v0.1/media/results.md).
- [Image](specification/v0.1/capabilities.md) and [video](specification/v0.1/media/video-capability.md) capability examples with JSON Schema 2020-12 constraints, role bounds and MIME types.

### Changed

- Tightened the shared Generation and capability schemas after compatibility checks found missing strict types and missing primary-output cardinality constraints. Corrected local by-key recovery status and uploaded PNG dimensions.
- Input roles are required in the draft. Capability responses replace the flat parameter map with `request_schema` and `output_roles`.
- Each successful item has one primary asset. Terminal `usage` measures successful primary images or actual seconds. [Execution errors](specification/v0.1/errors.md#execution-errors) describe missing outputs and per-item failures.
- A positive `Prefer: wait=N` budget is capped at 120 seconds. Default submission remains asynchronous.
