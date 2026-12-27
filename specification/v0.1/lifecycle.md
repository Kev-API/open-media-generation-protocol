# Generation lifecycle

[Core](overview.md) · [Errors](errors.md) · [Examples and races](review.md)

## Generation representation

Every successful creation, lookup, list entry and cancellation response uses the same generation object. These fields are required unless specified.

| Field | Meaning |
|---|---|
| `id`, `object` | Stable generation ID and literal `generation`. |
| `model`, `operation` | Accepted identifiers. |
| `status`, `revision` | State below and a positive integer starting at 1. Increase by one for every committed change to the generation. |
| `created_at`, `updated_at`, `deadline_at` | Acceptance, last change and absolute execution deadline, including queue time. The deadline is set at admission and is later than creation. |
| `finished_at` | Present exactly in terminal states, equal to the last update time. |
| `outputs` | Array of successful [asset references](assets.md#output-references), empty until terminal. |
| `item_errors` | Required on `partial`, optional on `failed` or `cancelled` as defined below. Omit when empty. |
| `error` | Required [error detail](errors.md) on `failed`. Otherwise omitted or null. |
| `cancel_requested` | Optional boolean, defaults to false. True once a cancellation request has been accepted. |
| `progress` | Optional integer percentage. If reported, 0–99 while active and 100 only on `succeeded`. For other terminal states, omit it or retain a value from 0–99. Omit when unknown. |
| `usage` | Required in terminal states for the [five profiles](media/overview.md#measure-delivered-media). Omit while active. Values are nonnegative. |
| `metadata` | Echo exactly when supplied. |

## Allowed transitions

```mermaid
flowchart LR
  Q[queued] --> R[running]
  Q --> C[cancelled]
  Q --> F[failed]
  R --> S[succeeded]
  R --> P[partial]
  R --> F
  R --> C
```

| Current | Next states |
|---|---|
| `queued` | `running`, `cancelled`, `failed` |
| `running` | `succeeded`, `partial`, `failed`, `cancelled` |
| `succeeded`, `partial`, `failed`, `cancelled` | None |

Accept at `queued`. Claim execution by committing `running` before invoking a model, even for an immediate result. Progress and cancellation flags may change without a state transition. Each committed change increments the revision. Reads never advance it. A poll can skip intermediate revisions.

Serialize state changes against the latest committed revision. The first valid terminal commit wins. Persist the outcome, successful asset identities, usage and settlement decision together. If a verified webhook destination is configured, atomically persist one notification intent for the terminal revision. Do not send completion webhooks for queued or running revisions. Repeated worker results, late cancellation confirmations and delivery retries MUST NOT change that decision or duplicate a charge.

## Outcome rules

Number requested result items from zero. Associated files such as a video and its tail frame share the same `index`. Each successful item has exactly one usable primary output and all required attachments. Preserve successful items when others fail.

| Status | Terminal invariant |
|---|---|
| `succeeded` | All requested items succeeded. At least one output and no item errors. |
| `partial` | At least one successful item and one failed item. No index appears in both sets. |
| `failed` | No successful items. A task error is required. Item errors may refine it. |
| `cancelled` | Cancellation confirmed before any successful item. Outputs are empty. Preserve any item errors committed before cancellation; cancelled items are not misreported as model failures. |

Each failed item is `{"index":1,"error":{"type":"urn:omgp:problem:content-filtered","code":"content_filtered","message":"Output declined."}}`. Include one entry per failed index, in ascending order. For a known count, success and partial outcomes account for every index exactly once at the item level. A missing optional attachment does not fail a primary item.

At or beyond `deadline_at`, an active job MUST finalize with `execution_timeout` for unfinished items, or as `failed` with that code if none succeeded. Apply the deadline before handling a competing transition. Never infer a timeout from a disconnected client. An external invocation MAY continue after this terminal decision. A later provider result MUST NOT change the generation or post a second settlement; the provider reconciles its external cost under its disclosed policy.

## Cancellation

`POST /v1/generations/{id}/cancel` takes no body. It is idempotent by generation ID. Resolve terminal cases first.

| Observation | Result |
|---|---|
| Already terminal | `200` with the existing result, even if cancellation lost the race. |
| Active, feature unavailable | `422 unsupported_feature`. No change. |
| Queued, cancellation wins claim | Prevent dispatch, commit `cancelled`, return `200`. |
| Running, request accepted | Persist `cancel_requested=true` once. Return `202` with `Location` and `Retry-After` until terminal. Repeats cause no additional cancellation. |

Execution may still complete. Only a confirmed stop can finalize cancellation. If it leaves some successful items, finalize `partial` with existing item failures and `item_cancelled` for unfinished items. If no item succeeded, finalize `cancelled` and preserve any failures already recorded. If all items finished, preserve the normal outcome. Cancellation does not delete assets. Cancellation status makes no promise about a refund or monetary charge. Providers disclose their billing rules separately. Report zero delivered primary units when cancelled. Apply any provider settlement at most once.
