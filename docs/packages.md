# Main Node connections

Import `github.com/PapilioVPN/node-bridge/bridge` from your Go module.
Use `bridge.New` for HTTP over the private Unix socket. Call
`CloseIdleConnections` when you finish using the client.

Use `bridge.NewGRPC` for a caller-owned gRPC connection.

```go
conn, err := grpc.NewClient("unix:///run/papiliovpn-node/host-grpc.sock",
    grpc.WithTransportCredentials(insecure.NewCredentials()))
if err != nil {
    return err
}
defer conn.Close()

client, err := bridge.NewGRPC(conn)
if err != nil {
    return err
}
```

The local example relies on the socket directory's owner-only permissions.
For a remote connector, configure authentication and encryption on the
connection you pass into the Bridge. Calls take the caller's context.
The same methods are available on both clients.

| Method | Result |
| --- | --- |
| `Health` | Readiness and freshness of the host sample |
| `Stats` | Latest CPU, memory and bandwidth sample |
| `Info` | Host inventory |
| `StartMaintenance` | Submit a typed geodata, Xray binary or Main Node upgrade request under an immutable ID |
| `Maintenance` | Read the saved request and outcome by ID |
| `Engines` | Installed versions and observed engine status |
| `GeoIPBlock` | Applied destination policy for each selected interface |
| `GeoIPStatus` | Live destination policy for each selected interface |
| `GeoIPClear` | Cleared policy state for each selected interface |

## GeoIP

Stage a V2Ray-compatible GeoIP file on Main Node using its SHA-256 digest
as the filename. The default path is
`/var/lib/papiliovpn-node/geoip/<sha256>.dat`. Use the lowercase digest
in the filename.

```go
policies, err := client.GeoIPBlock(ctx, bridge.GeoIPRequest{
    Interfaces: []string{"wg0", "tun0"},
    Group:      "ir",
    SHA256:     digest,
})
```

The response follows the input interface order. An active policy includes
the applied digest, group, and IPv4 and IPv6 prefix counts. Main Node applies
all selected changes in one kernel transaction while the tunnels run.
Use `GeoIPStatus(ctx, "wg0", "tun0")` to check the live ruleset and
`GeoIPClear(ctx, "wg0", "tun0")` to remove those policies. Use status to
reconcile the outcome after a connection failure. Reapply policies after
a reboot or ruleset reset.

Invalid selections return gRPC `InvalidArgument` or HTTP 400. An absent
artifact returns `NotFound` or HTTP 404. Other policy failures return
`FailedPrecondition` or HTTP 409. The HTTP client returns `*bridge.HTTPError`
for a server error response.
