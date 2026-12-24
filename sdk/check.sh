#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")/.."
case "$OMGP_COMPAT_BASE_URL" in
    http://127.0.0.1:*|http://localhost:*) ;;
    *) echo "Paired fixture checks require a local host" >&2; exit 1 ;;
esac
PYTHONPATH=sdk/python python3 sdk/check.py
node sdk/check.mjs
