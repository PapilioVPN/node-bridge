# Contributing

Use the Go version in `go.mod` and run `go test ./...` and `go vet ./...`.
Public types and calls live in `bridge/`. Generated transport code and its
schema live in `internal/grpcapi/nodev1/`.

Take the schema from the supported Main Node package. Regenerate with
`bash scripts/gen-grpc.sh` using protoc 32.1, protoc-gen-go 1.36.12 and
protoc-gen-go-grpc 1.6.1.

Run the standalone consumer against the published Linux package in an
isolated user and network namespace.

```sh
fixture="$(mktemp -d)"
bash scripts/ci/native-fixture.sh "$fixture"
bash scripts/ci/check-consumer.sh "$fixture/papiliovpn-node"
```
