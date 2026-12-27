# Compatibility

The OpenAPI document defines shared request and response envelopes. Before submission, clients should read the selected model's capability document. A model may support a subset of operations, inputs, output roles and features.

| Contract surface | What must remain consistent |
|---|---|
| Version | Send the supported OMGP-Version on every request. Reject unsupported versions explicitly. |
| Idempotency | Persist the complete request with a fresh key. On an uncertain reply, recover using the same key and service. |
| Lifecycle | Poll the same Generation ID. Handle succeeded, failed, cancelled, expired and partial outcomes. |
| Assets | Fetch content only through an authorized Asset endpoint. Validate declared MIME and usage. |
| Events | Treat notifications as hints and resource reads as authoritative. Deduplicate event IDs and revisions. |
| Capabilities | Send only advertised fields and combinations. Do not infer support from a display name. |

Run the static contract suite and local HTTP suite using npm test. For another implementation, configure OMGP_COMPAT_BASE_URL and OMGP_TEST_TOKEN only for a disposable account. The suite may submit generations, so it can incur charges. Do not point it at production.

A passing fixture suite validates the tested contract paths. It does not certify a vendor account, model revision, geographic region, billing rule or operational capacity.
