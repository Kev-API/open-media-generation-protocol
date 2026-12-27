# Track and recover

## State decisions

| `status` | Client action |
|---|---|
| `queued`, `running` | Keep the Generation ID. Wait at least `Retry-After`, add bounded jitter and poll again. |
| `succeeded` | Stop polling and use outputs. |
| `partial` | Stop polling, keep successful items and report every `item_errors` entry. |
| `failed`, `cancelled` | Stop polling and surface the terminal error or cancellation. |

HTTP `200` from a read only means the read succeeded. Always inspect Generation `status`. Never infer completion from transport status or a client timeout.

## Recover a lost submission response

Keep the original request body, key, provider and first-attempt time before sending. If the response is missing, query `GET /v1/generations/by-key` with the same `Idempotency-Key`. If the lookup misses, replay the identical body and key only within the 24-hour recovery window. Do not switch to a new key to escape an uncertain outcome. A repeated key with a different body is a conflict.

## Select outputs

Group `outputs[]` and `item_errors[]` by original zero-based `index`, then select by role. Each successful item has one `primary`. Related media such as a video soundtrack shares the item's index. Use stable Asset IDs for reuse. A temporary URL can expire before the file does, and asset expiry never changes the Generation outcome.

Read [bounded wait](../specification/v0.1/generations.md#choose-a-wait-budget), [idempotency](../specification/v0.1/idempotency.md), [lifecycle](../specification/v0.1/lifecycle.md), [errors](../specification/v0.1/errors.md) and [asset access](../specification/v0.1/assets.md) for normative rules.
