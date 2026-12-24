# Draft clients

Run `node sdk/generate.mjs` after npm ci. The script derives operation names, paths, HTTP verbs and resource types from the checked-in OpenAPI and schema files. Commit the generated files. The handwritten clients use only platform HTTP, with redirects disabled and credentials scoped to the configured server. Node 22+ and Python 3.11+ are supported.

1. Set a trusted HTTPS origin and a project token. Localhost HTTP is allowed for development.
2. Inspect model capabilities. Only pass advertised fields. Persist a unique key and the complete request before create.
3. Set the optional wait budget to 0–120 seconds. After a lost reply recover by key on the original service. Never create a replacement automatically.
4. Poll the same ID to completion. Handle partial results by index. Download through the authorized asset endpoint, or pass an available primary image as a first frame within the same project.
5. Use a new key for a new intent. Follow the provider's file retention rules. See the [protocol guides](../guides/README.md).

Run the paired checks against a disposable local deployment with a demo-image model. They submit fixture jobs. Never run them against a billable model.

With OMGP_COMPAT_BASE_URL and OMGP_TEST_TOKEN set for the local disposable instance, run `bash sdk/check.sh`. The checks cover discovery, same-key replay and recovery, waiting and authenticated download. Set OMGP_LAB_PARTIAL only with an explicit lab/partial fixture model for the partial-delivery checks.
