#!/usr/bin/env bash
set -euo pipefail

repo=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
out=${1:?pass the download directory}
version=$(cat "$repo/scripts/ci/node-release.txt")
archive=papiliovpn-node-linux-amd64.tar.gz
release=https://github.com/PapilioVPN/node/releases/download/v$version
mkdir -p -- "$out"
cd -- "$out"
for asset in "$archive" "$archive.sha256"; do
  curl --fail --silent --show-error --location --retry 4 "$release/$asset" --output "$asset"
done
sha256sum --strict -c "$archive.sha256"
tar -xzf "$archive" papiliovpn-node host.proto maint.proto
test "$(./papiliovpn-node -version)" = "$version"
cmp host.proto "$repo/internal/grpcapi/nodev1/host.proto"
cmp maint.proto "$repo/internal/grpcapi/nodev1/maint.proto"
