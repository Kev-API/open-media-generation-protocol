# Idempotency and recovery

[Core](overview.md) · [Creation](generations.md) · [Conflicts](errors.md)

## One user intent, one key

`POST /v1/generations` requires one `Idempotency-Key` header. Use a fresh UUIDv4 or another unpredictable value with 16–128 characters drawn from ASCII letters, digits, dot, underscore and hyphen. Send the value unquoted. Store the key, request, provider and first attempt time before transmission. Identical prompts with different keys are independent intents.

The lookup scope is the provider, project, stable authenticated principal and generation creation operation. It survives credential rotation. Recheck authorization before revealing a binding. A different principal cannot use the key to read the job.

The request identity consists of the pinned protocol version and the entire submitted JSON object, including `metadata` and `webhook`, before defaults. Canonicalize it with [RFC 8785 JSON Canonicalization Scheme](https://www.rfc-editor.org/rfc/rfc8785.html), then compare bytes. Object order and whitespace do not affect identity. Arrays are ordered. Unicode strings are not normalized. Canonicalization rejects duplicate keys and non-I-JSON values. Distinguish missing fields and different JSON types. `Prefer`, attempt IDs and credentials are outside the identity.

## Server decisions

After authentication, version checks, valid JSON parsing and key syntax checks, look up the key **before** request-schema and mutable checks such as current model availability or balance. For a new key, validate the request schema before admission. For an existing key, compare the canonical full JSON first, so any changed body, including a body that is now invalid, returns a conflict. Serialize competing admissions within the scope.

| Binding | Required outcome |
|---|---|
| None | Validate. If rejected before acceptance, create no job, binding, dispatch or charge. Otherwise atomically bind the intent, generation and dispatch record. |
| Same identity | Return the current generation under the [wait rules](generations.md#choose-a-wait-budget). Do not invoke the model, charge or emit a new event for a read. |
| Different identity | `409 idempotency_conflict`. Keep the original unchanged. |
| Concurrent decision still unresolved | Wait briefly or return `409 idempotency_in_progress` with `Retry-After`. Never create a competing generation. |
| Commit outcome unknown | Return `503 admission_unknown` if possible. Reconcile against durable state and fail closed until the decision is known. |

Retain the binding and readable generation throughout active execution and for **at least 24 hours after terminal commit**. Replays do not extend this guarantee. Providers may retain both longer. After pruning, the service may treat a key as new. Clients MUST never intentionally recycle keys. Lookups and generation resources MUST be private and non-cacheable. Apply per-principal rate limits to key lookups and keep key values out of routine access logs.

## If the first response is lost

```mermaid
sequenceDiagram
    participant C as Client
    participant S as Service
    C->>S: POST /v1/generations with key K
    S->>S: Commit K, gen_1 and dispatch intent
    S--xC: Response lost
    C->>S: GET /v1/generations/by-key with K
    S-->>C: 200 gen_1 at latest revision
    C->>S: GET /v1/generations/gen_1
    S-->>C: 200 same generation
```

`GET /v1/generations/by-key` requires the same `Idempotency-Key` and common headers. This read MUST NOT enqueue work. Return `200` with the latest generation, `Location` and, if active, `Retry-After`. Unresolved admissions follow the table. `404 not_found` means no visible binding at read time. An earlier request may still be in flight. Since admission commits before acknowledgement, a committed request is immediately discoverable after that commit.

If the ID is known, read it directly. Otherwise try lookup. On a miss, replay with the identical body and key only within 24 hours of the first attempt, allowing for clock and transit uncertainty. After that, reconcile with the provider before any new submission.

## Worker recovery

An external invocation can outlive a worker. Persist the dispatch identity before submission. Reuse an upstream deduplication mechanism or reconcile by the upstream reference. If acceptance is ambiguous and cannot be verified, do not blindly dispatch again or switch providers. Record the uncertainty, keep the generation active until resolved or timed out, and reconcile late evidence separately. The client key alone cannot guarantee exactly one third-party execution. The service MUST never issue a second upstream invocation solely because its own worker lease expired. If the upstream has no idempotency or reconciliation facility, record and surface the ambiguous state for operator resolution rather than silently retrying.
