# Run the experimental gateway

Start from the repository root. Install Docker Compose v2 and set OMGP_PASSWORD and OMGP_TOKEN to separate random hex values of at least 32 bytes. Keep them outside the checkout.

```sh
docker compose -f gateway/compose.yaml up -d --build
curl -fsS http://127.0.0.1:8090/readyz
OMGP_COMPAT_BASE_URL=http://127.0.0.1:8090 OMGP_TEST_TOKEN="$OMGP_TOKEN" npm run test:compat
```

The default provider returns a local calibration PNG and never contacts a paid service. Run behind TLS outside loopback. The API binds one project and token. The worker shares PostgreSQL and the private volume. The runtime advertises SSE. It keeps a terminal outbox for host integrations. Public webhook delivery, raw uploads, audio decoders and native billing are outside this standalone preview.

For bare binaries build with Go 1.26 or newer inside gateway. Set OMGP_DATABASE_URL, OMGP_STORAGE and OMGP_ROLE for each process. The API also reads OMGP_PROJECT, OMGP_TOKEN and optional OMGP_LISTEN. The gateway validates route configuration at startup. Paid execution requires an explicit operator decision and is disabled by default. To enable it mount a read-only JSON file at OMGP_ROUTES with OMGP_LIVE=true and the referenced key environment variables. Use identical profiles on both roles. Reject deployments that change profiles while jobs are in flight. Supply a trusted origin, restrict egress and mount the operator's own secrets.

```json
[{"Profile":{"ID":"my-image","Family":"openai","Revision":"1","Operation":"image.generate","Upstream":"my-remote-image","MIME":"image/png","MaxCount":1},"Base":"https://vendor.example","KeyEnv":"OMGP_PROVIDER_IMAGE","FileHosts":["files.example"]}]
```

Use separate database and file volumes per installation. Stop admission, drain work, stop the worker and back up the database with pg_dump and the volume together. Restore into a fresh database and empty volume with matching ownership. Run the pinned image and verify historical lookup and download before resuming. Migrations are additive at startup. Retain the prior image and compatible workers for rollback. No draft tag is a stable release. Monitor disk and limit traffic before enabling paid dispatch.

Verified on 2026-12-25 with PostgreSQL 15.20. A fresh Compose project produced a 568-byte PNG. The local HTTP suite passed the supported image and SSE checks. A pg_dump and file-volume restore to an empty installation preserved byte-identical authorized reads. The fixture profile does not advertise editing, video, direct uploads or cancellation.

Wait for a successful GET /readyz before sending requests, including after restarts. A mapped TCP port alone does not indicate that migrations have completed.

The draft image includes the project license and [third-party dependency texts](THIRD-PARTY-NOTICES.txt) under /licenses. Check [the compatibility matrix](../docs/v1/engineering/adapter-matrix.md) before enabling any route and consult the [upgrade checklist](../docs/v1/engineering/release-candidate.md) for rollback and retirement.
