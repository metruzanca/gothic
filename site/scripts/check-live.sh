#!/usr/bin/env bash
set -euo pipefail

base="${BASE_URL:-https://gothic.run}"
base="${base%/}"

health="$(curl -fsS "$base/healthz")"
if [ "$health" != '{"status":"ok"}' ]; then
	echo "healthz: unexpected body: $health" >&2
	exit 1
fi
echo "/healthz 200"

for path in / /taste /guide/quickstart /guide/procedures; do
	status="$(curl -sS -o /dev/null -w '%{http_code}' "$base$path")"
	echo "$path $status"
	if [ "$status" != "200" ]; then
		exit 1
	fi
done
