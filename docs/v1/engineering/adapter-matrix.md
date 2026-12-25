# Draft support matrix

2026-12-25. The contract covers five media types and seven operations. The following matrix describes the official adapter implementation. A route requires separate operator verification against a specific upstream model and region.

| Family and revision | Operation | Input | Output acquisition | Evidence |
|---|---|---|---|---|
| openai 1 | image.generate | prompt, one image | inline or anonymous HTTPS | controlled and one live compatible image route |
| openai 1 | video.generate | prompt, configured seconds | job ID, poll, authenticated content | controlled and one live compatible video route |
| wan 1 | image.generate | prompt | regional async task and HTTPS | offline fixtures |
| wan 1 | video.generate | first frame PNG, prompt, seconds | regional async task and HTTPS | offline fixtures |
| [minimax 1](b2-native.md) | video.generate | prompt, 4–15 seconds | task ID, poll, anonymous HTTPS | offline fixtures |
| fixture 1 | image.generate | prompt | local PNG | local PostgreSQL and HTTP |

The two live samples came through an independent host. They establish successful delivery on those compatible routes only. Native MiniMax and Wan remain controlled tests. No general model equivalence is asserted. Serving support for editing and audio depends on the host implementation. SDK support for a wire operation does not imply availability of an upstream route. Keep a model's frozen profile and worker compatible through its last outstanding task. Treat response shape changes and chargeable side effects as release blockers.

## Ownership and verification

Kev API maintains the openai, wan, minimax and fixture families in this draft. Re-run the [controlled interoperability test](interoperability.md) on each relevant update. Independent installations are responsible for verifying regional credentials, duration and size support, error policy, cost and capability advertising for each route they enable. Follow the [retirement procedure](release-candidate.md) before replacing a live revision.

The openai video adapter accepts an opaque short ID or a single namespace and ID separated by a colon. Empty error strings carry no failure signal. A reply with two IDs must contain identical IDs or a qualified ID and its exact suffix. Uncertain submissions stay quarantined. Poll results must resolve to the original handle.
