# Protocol versioning and compatibility

This policy governs the HTTP protocol, its schemas and machine-readable contract. It does not assign releases to an SDK or hosted service.

## Version identifiers

Use Semantic Versioning as `MAJOR.MINOR.PATCH`. The protocol version is sent verbatim in `OMGP-Version: vMAJOR.MINOR.PATCH`. OpenAPI `info.version` uses the same value without the leading `v`. For example, `OMGP-Version: v1.2.3` pairs with `info.version: 1.2.3`.

Use a semantic version on every published request. The first release is v0.1.0. Consumers may evolve on an optional-field basis while retaining the compatibility guarantees in this policy.

## Change classification

| Release change | Examples |
|---|---|
| PATCH | Editorial corrections, repaired examples or clarifications that preserve every valid request and observable result |
| MINOR | New optional fields, operations, response extensions or advertised capabilities that old clients can ignore |
| MAJOR | Required-field changes, changed defaults, units, existing status or error meaning, removed operations, tightened accepted input, or incompatible state transitions |

When classification is uncertain, treat it as breaking and use MAJOR. Do not use a MINOR version to quietly make previously accepted input invalid. Keep old major versions readable while their published support window is active. State that window and any deprecation date in the release notes before removal.

## Required consistency

For every release, update the OpenAPI `info.version`, the `OMGP-Version` header schema, README version, changelog heading and Git tag together. A server MUST reject an unsupported version with `400 unsupported_version`. It MUST NOT silently reinterpret a request under another version. Accepted generations remain readable under their original protocol version for the resource retention period.

Use annotated Git tags named `vMAJOR.MINOR.PATCH` for stable releases. Use annotated tags named vMAJOR.MINOR.PATCH. Publish the changelog, compatibility report, migration notes and machine-readable contract from the same commit. Package versions for tools in this repository do not determine the protocol version.

## Release gate

Before publishing a stable release, run `npm ci`, `npm test` and `npm run release:check` on a clean checkout. The test command covers OpenAPI and JSON Schema, positive and negative examples, deliberately incompatible fixtures, and the local reference service. To assess another implementation, run the compatibility suite separately with a dedicated test account and explicitly configured `OMGP_COMPAT_BASE_URL` and `OMGP_TEST_TOKEN`. Generation requests can incur provider charges. Never target a production account for this suite.

`npm run release:dry-run` creates a unique annotated local-only tag, verifies that Git recorded it as an annotated tag, and deletes it. It does not push, publish a package or create a hosted release.
