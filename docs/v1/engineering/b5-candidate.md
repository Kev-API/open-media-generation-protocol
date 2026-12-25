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
