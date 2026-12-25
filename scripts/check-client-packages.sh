#!/usr/bin/env bash
# An external consumer installs both packaged clients. Only local fixture URLs are allowed.
set -euo pipefail
cd "$(dirname "$0")/.."
[[ ${OMGP_COMPAT_BASE_URL:-} =~ ^http://127\.0\.0\.1:[0-9]+$ && -n ${OMGP_TEST_TOKEN:-} ]] || {
  echo "Expected a local test deployment with demo-image" >&2
  exit 1
}
root="$PWD"
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
export PATH="$root/node_modules/.bin:$PATH"
cp -R sdk/python "$tmp/python"
python3 -m venv "$tmp/client"
py="$tmp/client/bin/python"
"$py" -m pip wheel -q --no-deps --wheel-dir "$tmp" "$tmp/python"
"$py" -m pip install --no-index -q "$tmp"/*.whl
npm pack ./sdk/typescript --pack-destination "$tmp" --silent
if [[ -n "${OMGP_CANDIDATE_DIR:-}" ]]; then
  [[ "$OMGP_CANDIDATE_DIR" == /* && -d "$OMGP_CANDIDATE_DIR" ]]
  cp "$tmp"/*.whl "$tmp"/omgp-client-*.tgz "$OMGP_CANDIDATE_DIR/"
fi
cp sdk/check.py "$tmp/check.py"
sed 's#\./typescript/client\.ts#@omgp/client#' sdk/check.mjs >"$tmp/check.mjs"
cd "$tmp"
npm install --no-fund --no-audit --ignore-scripts --offline ./omgp-client-*.tgz
cat > consumer.mts <<'TS'
import { Client, type GenerationCreate } from "@omgp/client"
const body: GenerationCreate = {operation:"image.generate", model:"demo-image", input:[{type:"text", role:"prompt", text:"fixture"}]}
export const check = (client: Client, key: string) => client.create(body, key)
TS
tsc --strict --target es2022 --module NodeNext --noEmit consumer.mts
"$py" -I "$tmp/check.py"
node check.mjs
GOWORK=off go run "$root/compatibility/consumer/main.go"
