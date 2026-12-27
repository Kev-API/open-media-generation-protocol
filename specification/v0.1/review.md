# Required implementation review cases

[Core](overview.md) · [Generation](generations.md) · [Idempotency](idempotency.md) · [Lifecycle](lifecycle.md)

An implementation is not interoperable if two reasonable clients or services can produce contradictory financial or terminal outcomes. Verify these cases against the written contract before freezing v0.1. The expectations below are normative cross-checks.

| Case | Concurrent timeline | Required observable result |
|---|---|---|
| New asynchronous submission | Validate, persist key binding plus generation and dispatch intent, return before model completion | One accepted ID, HTTP 202, Location, Retry-After. No upstream work may be lost after acknowledgement. |
| Bounded wait completes | Same submit uses `Prefer: wait=120` and reaches a terminal state before timeout | HTTP 200 returns this generation. Its outcome is terminal even when `failed`, and `Preference-Applied` reports the effective wait. |
| Bounded wait ends | Same submit still runs at 120 seconds | HTTP 202 with the same ID and `Retry-After`; the applied wait is reflected in `Preference-Applied`. Job continues and can be read. A proxy disconnect does not set cancellation. |
| Commit then response lost | Server commits gen_1; response never arrives; client GETs by key | Read-only lookup returns gen_1. Replay with same body/key also returns gen_1. One dispatch intent and at most one settlement. |
| Concurrent duplicate | Ten matching POSTs with same scope, key and canonical request race | All resolve to the one binding. No second ID, dispatch or charge. |
| Terminal replay | Same body and key are submitted after the generation is terminal | Return the same terminal resource. No new dispatch, settlement or webhook event is created. |
| Key conflict | Concurrent requests use the same scope and key but different canonical input | One binding wins. The other receives 409 idempotency_conflict without modifying the winner. |
| Replay after model catalog changes | Accepted generation is read or replayed after the model becomes unavailable | Existing generation remains readable and the replay does not submit or charge again. |
| Funding rejection | Admission is refused before a binding commits | HTTP 402; no generation, dispatch intent or usage settlement. |
| Cancel queued job | Worker claim and queued cancellation race | Exactly one wins the queue claim. If cancellation commits first, no upstream invocation is sent and state is cancelled. |
| Cancel running job | Remote cancel races with successful model completion | A confirmed cancellation cannot erase an already committed terminal result. If some items succeeded, report partial with per-item outcomes. |
| Deadline while remote runs | Local execution deadline commits failure or partial; remote reports later | The committed terminal revision and settlement are unchanged. External cost is reconciled separately. |
| [Role exclusions](media/video-capability.md) | Combine `first_frame` and `reference_image` on `demo-video` | `422 invalid_input` before acceptance. No task, dispatch or settlement. Other models require their own schema check. |
| Changed capability | A retry follows an update to role counts, defaults or output rules | Same key and original request recover the frozen Generation. A new key uses the current rules. |
| [Group result](media/results.md#four-images-one-filtered) | Four images requested, index 2 filtered | `partial` keeps indexes 0, 1, 3. Report `content_filtered` for index 2 and `image_count` of 3. |
| [Mixed video outputs](media/results.md#one-video-four-files) | Five-second primary, audio track, last frame and subtitle | All share index 0. Only the movie contributes to `video_seconds` of 5. |
| Required attachment | Two requested items, one lacks a mandatory subtitle | Exclude that item's files, report `invalid_output` and retain the other item. Optional subtitle omission is allowed. |
| Music stems | One 90-second mix includes two stems | Each stem has a distinct label. `audio_seconds` equals 90. |
| Speech script | A model receives `prompt` in place of `script` | `422 invalid_input` before acceptance. Preserve the text for the caller to correct. |
| Sound duration | Two clips of 0.75 s and 1.5 s, each played repeatedly | `audio_seconds` equals 2.25. Count each stored primary once. |
| Repeated status read | GET is repeated, or response carries an expiring URL | Reading does not create work, change generation revision or renew file retention. URL renewal cannot extend beyond file expiry. |
| Replayed SSE | Consumer reconnects at revision 2 but receives revision 2 again after delivery retry | Ignore duplicate by generation ID and revision. Apply no older revision over a newer snapshot. |
| Replayed webhook | A terminal completion event is retried after the receiver already processed it | Verify the signature, deduplicate by stable event ID, and do not repeat the side effect. The terminal generation remains authoritative. |
| Callback SSRF attempt | Registered URL resolves privately now or changes after registration | Reject before delivery. Do not follow redirects or send provider credentials. |
| Webhook key rotation | Old and new signed deliveries overlap | Both signatures validate during the declared grace interval; the new key is shown only once. |
| Expired asset | Generation result exists, file is past expiry, signed URL may still be replayed | No fresh URL. Known authorized asset returns 410. Historical Generation remains terminal and is never silently regenerated. |

For each case, inspect HTTP status and headers, resource ID and revision, persisted settlement count, upstream invocation count, output indexes, retry disposition and safe logs. A client transport failure is not the same assertion as a provider HTTP response. A conforming provider cannot claim exactly-once upstream execution where the upstream offers no idempotency or reconciliation facility.
