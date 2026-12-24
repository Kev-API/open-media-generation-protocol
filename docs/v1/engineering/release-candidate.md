# Unreleased interoperability candidate

2026-12-25 · [Implementation](implementation.md) · [Support matrix](adapter-matrix.md) · [Self-hosting](../../../gateway/README.md)

| Area | Evidence required before distribution |
|---|---|
| Source | Extract a clean Git tree. Install from lockfiles, vet and race-test Go modules separately, regenerate clients with no diff, lint OpenAPI and run compatibility and release checks |
| Applications | Install a Python wheel and a Node package with ESM and declarations. Exercise both SDKs and a separate standard-library consumer against two local services. Compare task identity, status, usage and authorized bytes |
| Reliability | Rehearse PostgreSQL initialization, restart and recovery by key. Cover partial delivery where advertised. Preserve unknown dispatches for reconciliation. Never retry a request on a different endpoint |
| Scope | Distinguish actual, controlled and untested routes. Maintain component versions, license texts, configuration and migration notes. A passing fixture check does not establish provider support |

## Upgrade and retirement

1. Pin the source commit, provider family, adapter revision, upstream region and configuration for each operation. Record a schema backup and file inventory together. Test restores before rollout.
2. Check compatibility with in-flight jobs and previous readers on a disposable database. When a mapping changes, use a new model ID or drain the old workers before changing it. The preview cannot automatically migrate active upstream handles.
3. Route new traffic gradually. Preserve original projects, keys, GETs, event history and downloads. Pause new admissions on uncertainty or accounting drift. Roll back the front end first, leave compatible workers running through settlement and retain all records.
4. Announce the affected model, operation, last submission date and file retention window. Reject new intents only after notice. Verify no active leases, unknown acceptances, pending delivery or callbacks before removing a provider. Never forward a retired key to a replacement provider.
5. Require separate publication review before creating a tag, registry package, image or public model support claim. Pin image digests, archive all third-party notices and record the exact compatibility report with each distribution.

Client checks cover authorized Asset metadata and content. The optional SSE helper accepts a parsed event, validates the subject, type, generation, cursor and revision, rejects malformed frames and ignores stale revisions. The application owns the stream. On disconnect or parse error, read the authoritative generation by ID. Recover an uncertain submission by the original key.

## License evidence

The first-party modules, clients and standalone gateway use [Apache-2.0](../../../LICENSE). The [compiled dependency notices](../../../gateway/THIRD-PARTY-NOTICES.txt) cover the Go standard library, nine Go modules and their pinned versions. The standalone container carries both files. Run scripts/notices.py on a clean checkout to regenerate the dependency texts. The Python and Node clients use platform HTTP and have no extra runtime packages. TypeScript and the Node contract tooling are development dependencies. PostgreSQL and the Alpine base retain their own distribution licenses. Review base image notices and immutable image references before publication. Proprietary recordings, operator credentials and host code are excluded.

## Candidate exercise · 2026-12-25

- A clean source export with no dependencies installed passed npm ci, OpenAPI lint, nine static tests, two HTTP tests against the simulator, version checks and all three example clients. Six independent Go modules passed verification, vet and race tests with disposable PostgreSQL and a five-second local interop fixture. Regenerated types and notices matched. Both walkthroughs have five identical code blocks.
- On a separate database, an independently built standalone binary passed the two HTTP suites for its advertised image profile. Upload, edit and video checks were skipped for that profile. The same packaged clients and an independently authored Go HTTP consumer recovered one task and decoded a PNG against both standalone and embedded services. The embedded fixture also returned partial output.
- A clean Compose exercise on Linux amd64 using a temporary PostgreSQL 15 instance verified both packaged notice files, a 568-byte PNG and byte-identical content retrieved by the original key after restart. Local candidate image ID was sha256:97c326e86ee49f4012ccba338675f7f255f562392778b7e2a7bd9a961f955921. Temporary services, volumes and the candidate image were removed. No registry upload, public tag or third-party certification was performed.
