# Maintaining the Open Media Generation Protocol

For client integration, start with [ai-context.md](ai-context.md). This file covers work on the repository.

## Scope

- The repository contains the protocol draft, SDKs, experimental Go modules, an optional PostgreSQL gateway and an in-memory teaching simulator. Keep paid dispatch off in tests. Run scripts/test-implementation.sh for implementation changes. Reviewing the specification needs no dependencies, credentials or network access. Running the simulator requires Python 3; the cURL and Python examples use the system runtimes, and the TypeScript example uses Node 22 or newer.
- Keep the protocol independent of any provider’s hostname, billing, retention settings and internal implementation. Use fictional examples.
- Label proposed operations and optional capabilities. Keep draft identifiers distinct from published versions. Record changes under Unreleased in [CHANGELOG.md](CHANGELOG.md).
- Describe observable behavior and compatibility before changing the interface. For changes to retries or task state, include a lost-response example. For media parameters, specify units and combinations the provider can reject.

## Documentation

- Keep [README.md](README.md) and [README.zh-CN.md](README.zh-CN.md) in sync. Translate prose and preserve identical request and response examples.
- Use [llms.txt](llms.txt) as a short index. Link to existing files with repository-relative paths. Keep [ai-context.md](ai-context.md) focused on client decisions, status handling and recovery.
- Distinguish transport status from task status, generation IDs from asset IDs, and asset retention from URL expiry. Show how to recover an existing task before suggesting a new submission.
- Keep private credentials, signed URLs, account identifiers and internal deployment notes out of examples. Follow [SECURITY.md](SECURITY.md) for sensitive reports.

## Local checks

Run this offline check from the repository root with Python 3. It compares the two walkthroughs and parses the embedded JSON.

```sh
python3 - <<'PY'
import json, re
from pathlib import Path

def samples(name):
    content = Path(name).read_text(encoding="utf-8")
    return re.findall(r"`{3}(sh|json)\n(.*?)\n`{3}", content, re.S)

blocks = samples("README.md")
assert blocks and blocks == samples("README.zh-CN.md")
for lang, body in blocks:
    if lang == "json":
        json.loads(body)
    elif "--data '" in body:
        json.loads(body.split("--data '", 1)[1].rsplit("'", 1)[0])
PY
```

Run `./scripts/run-local.sh` to start the simulator and exercise the cURL, Python and available TypeScript clients end to end. This local run needs cURL and Python 3. Node 22 or newer enables the TypeScript example. No package installation or external network call is required.

Use Node.js 22.19.0 or newer. Run `npm ci && npm test` for OpenAPI 3.1 validation, static contract checks and local HTTP compatibility checks. Run `npm run release:check` to verify version metadata. `npm run release:dry-run` rehearses a local annotated tag and removes the temporary tag. See [compatibility and versioning](compatibility/README.md).

Follow all changed links, check heading anchors and run `git diff --check` for tracked changes. Check new files separately. Report the checks you ran and the limits of the evidence. Draft examples do not establish provider support.
