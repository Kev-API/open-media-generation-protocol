# Interoperability drill · 2026-12-25

Use disposable PostgreSQL, a private directory and the public generation API. Only the adapter transports are controlled. No external requests, real credentials or commercial services are required. The caller supplies a local five-second H.264 MP4 test file via OMGP_TEST_MP4. Exclude it from source control.

| Step | Observable requirement |
|---|---|
| Same image intent, different models | Both OpenAI-compatible inline image and Wan asynchronous image paths return a readable primary Asset. Separate keys intentionally identify two requests |
| Asset handoff | Submit the first image ID to Wan video. The host resolves the pinned input, the native body carries identical PNG bytes under first_frame |
| Recovery | Restart a worker after receiving a task ID. Query the same remote ID. Check one submission per generation and no credentials on media requests |
| Verification | Verify the downloaded video matches the supplied file, five seconds are reported, and another project cannot reuse the asset |

This exercise proves protocol interoperability with controlled responses. Real native account verification remains a separate operator task. No chargeable upstream requests are required.

Verified on PostgreSQL 15.20 with the Go race detector on 2026-12-25. Both image operations and the first-frame video completed. All seven expected upstream paths were called once each. The foreign project received HTTP 422 and could not resolve the source. Two worker reopenings retained the original handles. The MP4 download was byte-identical to the five-second fixture.
