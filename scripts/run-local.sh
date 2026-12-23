#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PORT="${PORT:-8787}"
BASE_URL="${BASE_URL:-http://127.0.0.1:${PORT}}"
LOG_FILE="$(mktemp)"
SERVER_PID=""
cleanup() {
  if [[ -n "$SERVER_PID" ]]; then
    kill "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
  fi
  rm -f "$LOG_FILE"
}
trap cleanup EXIT INT TERM

python3 "$ROOT_DIR/simulator/server.py" --host 127.0.0.1 --port "$PORT" >"$LOG_FILE" 2>&1 &
SERVER_PID=$!
for _ in $(seq 1 50); do
  if curl --silent --fail -H 'Authorization: Bearer local-dev' -H 'OMGP-Version: v0.1.0-draft' "$BASE_URL/v1/models/demo-image/capabilities" >/dev/null 2>&1; then
    break
  fi
  sleep 0.1
done
if ! kill -0 "$SERVER_PID" 2>/dev/null; then
  cat "$LOG_FILE"
  exit 1
fi

BASE_URL="$BASE_URL" python3 "$ROOT_DIR/examples/python/client.py"
BASE_URL="$BASE_URL" bash "$ROOT_DIR/examples/curl/run.sh"
if node --experimental-strip-types --version >/dev/null 2>&1; then
  BASE_URL="$BASE_URL" node --experimental-strip-types "$ROOT_DIR/examples/typescript/client.ts"
else
  echo "TypeScript example skipped. Node 22+ is required for built-in type stripping."
fi

echo "local simulator checks passed"
