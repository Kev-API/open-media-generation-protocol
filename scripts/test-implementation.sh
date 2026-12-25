#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOWORK=off
for module in core providers/transport providers/openai providers/alibaba providers/minimax runtime gateway; do
  (
    cd "$module"
    go mod verify
    go vet ./...
    go test -mod=readonly -count=1 -race ./...
    deps=$(go list -mod=readonly -deps ./...)
    if grep -Eqi 'QuantumNous/new-api|web-kev-api' <<<"$deps"; then
      echo "A host dependency was found in $module" >&2
      exit 1
    fi
  )
done
node sdk/generate.mjs
node test/delivery-clients.mjs
node_modules/.bin/tsc -p sdk/typescript
python3 scripts/notices.py
if [[ -e .git ]]; then
  git diff --exit-code -- sdk/python/omgp/_generated.py sdk/typescript/generated.ts gateway/THIRD-PARTY-NOTICES.txt
fi
