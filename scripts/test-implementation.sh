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
generated_files=(sdk/python/omgp/_generated.py sdk/typescript/generated.ts gateway/THIRD-PARTY-NOTICES.txt)
before_generation=$(git diff --binary HEAD -- "${generated_files[@]}")
node sdk/generate.mjs
node test/delivery-clients.mjs
node_modules/.bin/tsc -p sdk/typescript
python3 scripts/notices.py
after_generation=$(git diff --binary HEAD -- "${generated_files[@]}")
if [[ "$before_generation" != "$after_generation" ]]; then
  echo "Generated SDK or notice files changed during checks. Regenerate and commit the outputs." >&2
  git diff -- "${generated_files[@]}" >&2
  exit 1
fi
