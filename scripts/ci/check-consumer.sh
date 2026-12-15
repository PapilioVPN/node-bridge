#!/usr/bin/env bash
set -euo pipefail

repo=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
binary=$(realpath -- "${1:?pass the Main Node executable}")
tag=${2:-}
module=github.com/PapilioVPN/node-bridge
work=$(mktemp -d)
trap 'find "$work" -depth -delete' EXIT
export GOWORK=off
go_version=$(cd "$repo" && go list -m -f '{{.GoVersion}}')
cd "$work"
go mod init example.test/node-consumer
go mod edit "-go=$go_version"
if [[ -n $tag ]]; then
  for ((attempt=1; ; attempt++)); do
    if go get "$module/bridge@$tag"; then break; fi
    if (( attempt == 5 )); then exit 1; fi
    sleep "$((attempt * 3))"
  done
  test "$(go list -m -f '{{.Version}} {{if .Replace}}replaced{{else}}original{{end}}' "$module")" = "$tag original"
else
  go mod edit "-require=$module@v0.0.0" "-replace=$module=$repo"
fi
cp "$repo/integration/node_test.go" .
go mod tidy
go test -c -o consumer.test .
PAPILIO_TEST_NODE_BIN="$binary" unshare -Urn ./consumer.test -test.v
