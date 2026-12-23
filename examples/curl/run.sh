#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8787}"
AUTH=( -H 'Authorization: Bearer local-dev' -H 'OMGP-Version: v0.1.0-draft' )
key="curl-$(python3 - <<'PY'
import uuid
print(uuid.uuid4().hex)
PY
)"
tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT

curl_json() {
  curl --silent --show-error --fail-with-body "$@"
}

curl_json "${AUTH[@]}" "$BASE_URL/v1/models/demo-image/capabilities" > "$tmp_dir/capabilities.json"
python3 - "$tmp_dir/capabilities.json" <<'PY'
import json, sys
value = json.load(open(sys.argv[1]))
assert value["model"] == "demo-image"
assert any(item["operation"] == "image.generate" for item in value["operations"])
PY

curl_json "${AUTH[@]}" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: $key" \
  -X POST "$BASE_URL/v1/generations" \
  --data '{"model":"demo-image","operation":"image.generate","input":[{"type":"text","role":"prompt","text":"A lighthouse at dawn"}],"parameters":{"count":1}}' > "$tmp_dir/accepted.json"
generation_id="$(python3 - "$tmp_dir/accepted.json" <<'PY'
import json, sys
print(json.load(open(sys.argv[1]))["id"])
PY
)"

curl_json "${AUTH[@]}" -H "Idempotency-Key: $key" "$BASE_URL/v1/generations/by-key" > "$tmp_dir/recovered.json"
python3 - "$tmp_dir/recovered.json" "$generation_id" <<'PY'
import json, sys
assert json.load(open(sys.argv[1]))["id"] == sys.argv[2]
PY

for attempt in $(seq 1 20); do
  curl_json "${AUTH[@]}" "$BASE_URL/v1/generations/$generation_id" > "$tmp_dir/generation.json"
  status="$(python3 - "$tmp_dir/generation.json" <<'PY'
import json, sys
print(json.load(open(sys.argv[1]))["status"])
PY
)"
  case "$status" in
    succeeded|partial|failed|cancelled) break ;;
    *) sleep 0.1 ;;
  esac
done

asset_id="$(python3 - "$tmp_dir/generation.json" <<'PY'
import json, sys
value = json.load(open(sys.argv[1]))
assert value["status"] == "succeeded"
print(next(item["id"] for item in value["outputs"] if item["role"] == "primary"))
PY
)"
curl_json "${AUTH[@]}" "$BASE_URL/v1/assets/$asset_id/content" --output "$tmp_dir/asset.bin"
test -s "$tmp_dir/asset.bin"
printf 'cURL example passed: %s -> %s\n' "$generation_id" "$asset_id"
