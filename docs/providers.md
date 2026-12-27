# Provider adapters

Adapters implement a provider API family behind the common Runtime interface. They may be used by an OMGP host without requiring that host to adopt the standalone gateway.

| Adapter family | Implemented operation | Inputs and result | Evidence in this repository |
|---|---|---|---|
| OpenAI-compatible | Image generation and asynchronous video generation | Capability-specific prompt and parameters, Generation, validated primary Asset | Module tests and local controlled interop |
| Alibaba Cloud Model Studio (Wan) | Image generation and first-frame video generation | Prompt, optional authorized PNG first frame, async task and Asset | Controlled module tests |
| MiniMax | H3 video generation | Prompt, bounded duration, async task and MP4 Asset | Controlled module tests |
| Fixture | Example image generation | Synthetic prompt and deterministic PNG | Local standalone gateway |

Evidence describes repository tests. It is not a claim that every region, account, model revision or reseller endpoint has been verified. Before enabling a paid route, record the official API family and revision, exact model identifier, region, base URL, accepted parameters, returned task identity, output validation and charging basis. Never infer official routing from a model display name.

The first release includes adapter modules with deterministic test coverage. Operators must supply their own credentials, price rules, network policy and provider terms. A live adapter check can incur provider charges and should use a bounded test account.

Use a distinct profile when a reseller exposes a compatible surface. Do not silently route a native-vendor model through a reseller or claim native compatibility based only on an alias.
