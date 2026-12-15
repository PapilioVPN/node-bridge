#!/usr/bin/env bash
set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
schema=internal/grpcapi/nodev1
mapping=Mhost.proto=github.com/PapilioVPN/node-bridge/internal/grpcapi/nodev1
maint=Mmaint.proto=github.com/PapilioVPN/node-bridge/internal/grpcapi/nodev1
protoc -I "$schema" --go_out="paths=source_relative,$mapping,$maint:$schema" \
  --go-grpc_out="paths=source_relative,$mapping,$maint:$schema" "$schema/host.proto" "$schema/maint.proto"
