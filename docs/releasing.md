# Releasing OMGP

The protocol uses semantic versions in both the OpenAPI document and the OMGP-Version header. Published tags are annotated and named vMAJOR.MINOR.PATCH.

Before a release:

1. Review the proposed contract and compatibility impact. Preserve previous major versions for their published support window.
2. Update OpenAPI, schema, SDK types, package versions, changelog and README together.
3. On a clean checkout, run npm ci, npm test, npm run release:check and scripts/test-implementation.sh.
4. Verify generated client files and dependency license notices have no unexplained changes.
5. Build the standalone gateway and local packages from the same source commit. Generate a CycloneDX inventory for distributed components.
6. Review provider claims separately from fixture results. Document supported parameters, upstream identifiers and operational requirements.
7. Create an annotated version tag and publish the source, compatibility report, license notices, SBOM and checksums from that commit.

Do not publish credentials, test accounts, signed media URLs, internal operational reports or published deployment details. Package versions for SDKs and tools are distinct from the HTTP protocol version.
