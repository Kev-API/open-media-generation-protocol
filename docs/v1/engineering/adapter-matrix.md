# Draft support matrix

2026-12-25. The contract covers five media types and seven operations. The following matrix describes the official adapter implementation. A route requires separate operator verification against a specific upstream model and region.

| Family and revision | Operation | Input | Output acquisition | Evidence |
|---|---|---|---|---|
| openai 1 | image.generate | prompt, one image | inline or anonymous HTTPS | offline fixtures |
| openai 1 | video.generate | prompt, configured seconds | job ID, poll, authenticated content | offline fixtures |
| wan 1 | image.generate | prompt | regional async task and HTTPS | offline fixtures |
| wan 1 | video.generate | first frame PNG, prompt, seconds | regional async task and HTTPS | offline fixtures |
| fixture 1 | image.generate | prompt | local PNG | local PostgreSQL and HTTP |

No general model equivalence is asserted. Serving support for editing and audio depends on the host implementation. SDK support for a wire operation does not imply availability of an upstream route. Keep a model's frozen profile and worker compatible through its last outstanding task. Treat response shape changes and chargeable side effects as release blockers.
