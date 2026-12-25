# B5 · Draft distribution rehearsal

Scope is private validation of a pinned source tree. Preserve v0.1.0-draft on the wire. Keep TypeScript private, the Python package a development build and all Go modules in the same source distribution. Do not publish tags, packages, images or provider certifications.

| Boundary | Check |
|---|---|
| Contract | Document optional Webhook delivery reads and manual redelivery in OpenAPI, generate client types, verify pagination, status, metadata and role isolation. Never include payloads, secrets or URLs in delivery metadata. |
| Clients | Pack and install TypeScript and Python in a fresh directory. Exercise a separate Go consumer, by-key recovery and authorized bytes. |
| Standalone | Build with only the public components. Use an isolated database and media volume. Restart and recover a result. Check packaged licenses, compiled dependencies, image identity and package inventory. |
| Release | Generate a CycloneDX inventory, checksums, a compatibility matrix and rollback notes. Rehearse the release locally, remove temporary references. Distinguish controlled and live provider evidence. |

```text
Clean export → specification and generated types → module tests
             → independent server + clients → restart → inventory + review
```

Any change to the protocol, providers or client generation requires a fresh candidate. No implementation can infer support for optional operations solely from the generated SDK. A public release requires separate approval.

## Distribution boundaries

| Artifact | Identifier | Installation |
|---|---|---|
| OpenAPI 3.1 and JSON Schema | v0.1.0-draft | Read the source bundle, pin the header |
| TypeScript | @omgp/client 0.1.0-draft.0 | Node 22.19+, install the local tarball |
| Python | omgp-client 0.1.0.dev0 | Python 3.11+, install the local wheel |
| Core, transport, providers, runtime and gateway | Same Git commit | Go 1.26+, build with local module replacements and GOWORK=off |
| Container | Local immutable image ID | Linux amd64, standalone PostgreSQL and a private shared volume |

The standalone gateway has no public callback management API. The client
operations are optional. See the [evidence matrix](adapter-matrix.md) and
[upgrade procedure](release-candidate.md). A lost redelivery response requires
an event lookup before any further manual action.

Run scripts/test-implementation.sh and scripts/check-client-packages.sh as in
the compatibility workflow. Set OMGP_CANDIDATE_DIR to an empty absolute path
for the package copies. For the container inventory, copy /usr/local/bin/omgp
and /lib/apk/db/installed from a stopped candidate container. Check the two
packaged licenses against the source. Supply the immutable Docker ID to the
inventory tool. Preserve SHA256SUMS for the source, packages, binary, SBOM
and image archive. The inventory covers the runtime distribution. It excludes
build tools and the separately deployed database.

```sh
python3 scripts/candidate-inventory.py ./omgp ./*.whl ./*.tgz \
  --image-id "$IMAGE_ID" --apk-db ./installed >sbom.cdx.json
```

## Private rehearsal result · 2026-12-25

Source ec714e4341c1539c5da15cf6260954f7d3fbc737. Both walkthroughs match. A clean export passed OpenAPI lint, 10 contract tests and two HTTP suites against the simulator. Seven Go modules passed verification, vet and race checks, including PostgreSQL and a local MP4 fixture. Regenerated types and dependency notices matched. Python, cURL and TypeScript examples passed. The optional delivery clients passed a local HTTP recorder test. The local annotated rehearsal tag was removed.

The standalone gateway passed both HTTP suites for its advertised capabilities. The separately installed wheel, npm tarball and independent Go consumer verified recovery and a downloadable PNG. A Linux amd64 Compose installation with PostgreSQL 15 recovered the same ID, usage and 568-byte PNG after both roles restarted. The local image, test services and volumes were removed after export. No registry upload or permanent tag was created.

The packaged license and compiled notices matched source. The 37-component CycloneDX 1.5 inventory passed schema and reference checks, including 17 Alpine packages. Build tools and the external database are excluded. The distribution remains unsigned and private.

| Artifact | SHA-256 |
|---|---|
| Source archive | 2b5d0c950e9c94941c9dfab2ca409578b215fc69ed95b0c5b70115281a4d80f2 |
| Python wheel | d600b53e6cc0086e123c63e4e2c4068b4aef7c0067c37a75d48debbbb7586faa |
| TypeScript tarball | bda7f8f45ff77d46b07e27abf79af0bba620d131db360a0cc471a44b1035b3de |
| Image ID | f4225553fe1a74e976279337986028f62dd93d781bbd79114dc8df34917de6ea |
| Image archive | 96989a1142bc497e3886279aee833ac2468b3899a7fdc651e89f9c2c87af3ecd |
| SBOM | c1ccbd664354886fb2a77324c98cc309437fb47edf2bf63487d5d0b33f325e43 |
