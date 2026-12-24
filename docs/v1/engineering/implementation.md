# Implementation plan · draft

The English v0.1 contract governs the wire. A caller sends its original body and key. On a lost response the caller reads by key, retaining the same identity. The implementation is experimental and private until interoperability and operator review.

| Batch | Decision | Evidence |
|---|---|---|
| 12 | Keep profile, validation, capabilities and provider interfaces together in core. Version modules separately. | Exercise every operation with valid and rejected inputs and ensure no host dependencies. |
| 13 | One OpenAI-compatible image or video operation per profile. Prefer inline bytes to duplicate links. | Bounded parsing, missing data, errors in 2xx, authenticated downloads and connection loss. |
| 14 | Wan async text-to-image and first-frame video. Resolve the asset before building the native request. | Test native headers, input roles, polling and expiring file references offline. |
| 15 | The shared executor drives adapters. PostgreSQL owns admission, jobs, delivery, history and events in standalone mode. Hosts may supply transactional persistence. | Concurrent keys, lease takeover, ambiguous dispatch, item errors, deadlines and repeat delivery. |
| 16 | Default to a local fixture provider in Compose. Live providers require explicit opt-in. | Fresh database, restart, recovery, scoped download, repeat migration and rollback. |
| 17 | Generate bindings from the versioned contract. Python and TypeScript own recovery and waiting logic. | Exercise both against one local server without vendor credentials. |
| 18–22 | Link pinned modules in a host. Verify model combinations individually. | Black-box interoperability, reconcilable files and usage, mixed load, rollback and independent installation. |

```mermaid
flowchart LR
 A[Submit] --> B[Record intent]
 B --> C[Claim and fence]
 C --> D[Invoke once]
 D --> E[Poll or acquire]
 E --> F[Verify and stage]
 F --> G[Commit delivery and events]
 D --> H[Unknown acceptance]
 H --> I[Reconcile or expire]
```

Keep upstream credentials in operator configuration. Do not persist prompts in diagnostics or put signed URLs into public output. Limit outbound requests to approved destinations. The host owns money, identity and storage policy. The default runtime only measures successfully delivered media.
