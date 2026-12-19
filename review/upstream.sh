#!/usr/bin/env bash
# Run the pinned Go implementation without changing the source checkout.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
make -s -C "$here/.." fallback
root=$(cd "${1:?pass the path to a clean MyGo checkout}" && pwd)
test "$(git -C "$root" rev-parse HEAD)" = 803ebeeab94e8a0a4ded12d805ee9d74a377f69b
git -C "$root" diff --quiet HEAD -- ui
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cp "$here/edge.go.txt" "$tmp/edge_test.go"
python3 - "$root" "$tmp" > "$tmp/overlay.json" <<'PY'
import json, sys
print(json.dumps({"Replace": {sys.argv[1]+"/ui/rattlesnake_edge_test.go":sys.argv[2]+"/edge_test.go"}}))
PY
VECTORS="$tmp/vectors" CGO_ENABLED=0 go -C "$root" test -count=1 -overlay="$tmp/overlay.json" ./ui -run '^TestRattlesnake(Edge|Vectors)$' -v
VECTORS="$tmp/vectors" go -C "$here/../tests" test -count=1 -run "^TestOriginalVectors$" -v
