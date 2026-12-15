//go:build linux

package integration_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/PapilioVPN/node-bridge/bridge"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protowire"
)

func TestPackagedNode(t *testing.T) {
	binary := os.Getenv("PAPILIO_TEST_NODE_BIN")
	if binary == "" {
		t.Skip("run scripts/ci/check-consumer.sh with a Main Node executable")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	httpSocket, grpcSocket := filepath.Join(dir, "host.sock"), filepath.Join(dir, "grpc.sock")
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	maintDir := filepath.Join(dir, "maint")
	if output, err := exec.CommandContext(ctx, binary, "maint", "-dir", maintDir, "prepare").CombinedOutput(); err != nil {
		t.Fatalf("prepare maintenance: %v: %s", err, output)
	}
	cmd := exec.CommandContext(ctx, binary, "-socket", httpSocket, "-grpc-socket", grpcSocket,
		"-engine-dir", dir, "-geoip-dir", dir, "-maint-dir", maintDir)
	cmd.WaitDelay = 2 * time.Second
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		if err := cmd.Wait(); err != nil {
			t.Error(err)
		}
	}()

	httpClient, err := bridge.New(httpSocket)
	if err != nil {
		t.Fatal(err)
	}
	defer httpClient.CloseIdleConnections()
	conn, err := grpc.NewClient("unix://"+grpcSocket, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	rpcClient, err := bridge.NewGRPC(conn)
	if err != nil {
		t.Fatal(err)
	}
	for {
		value, err := httpClient.Health(ctx)
		if err == nil && value.Ready {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(25 * time.Millisecond):
		}
	}

	for _, client := range []*bridge.Client{httpClient, rpcClient} {
		info, err := client.Info(ctx)
		if err != nil || info.OS != "linux" || info.Hostname == "" || info.NodeVersion == "" {
			t.Fatalf("host inventory: %+v, %v", info, err)
		}
		stats, err := client.Stats(ctx)
		if err != nil || !stats.Ready || stats.MemTotal == 0 {
			t.Fatalf("host statistics: %+v, %v", stats, err)
		}
		engines, err := client.Engines(ctx)
		if err != nil || len(engines) != 3 {
			t.Fatalf("engine observations: %+v, %v", engines, err)
		}
	}
	t.Run("maintenance operation is shared across transports", func(t *testing.T) {
		req := bridge.MaintRequest{ID: strings.Repeat("a", 32), Kind: bridge.UpdateXray, Binary: strings.Repeat("b", 64)}
		op, err := httpClient.StartMaintenance(ctx, req)
		if err != nil || op.Request != req || op.State != bridge.MaintQueued {
			t.Fatalf("submit over HTTP: %+v, %v", op, err)
		}
		again, err := rpcClient.StartMaintenance(ctx, req)
		if err != nil || !reflect.DeepEqual(op, again) {
			t.Fatalf("replay over gRPC: %+v, %v", again, err)
		}
		conflict := req
		conflict.Binary = strings.Repeat("c", 64)
		if _, err := rpcClient.StartMaintenance(ctx, conflict); status.Code(err) != codes.AlreadyExists {
			t.Fatalf("changed request under the same ID: %v", err)
		}
		if output, err := exec.CommandContext(ctx, binary, "maint", "-dir", maintDir, "-engine-dir", dir, "run").CombinedOutput(); err != nil {
			t.Fatalf("execute maintenance fixture: %v: %s", err, output)
		}
		for _, path := range []struct {
			name   string
			client *bridge.Client
		}{{"HTTP", httpClient}, {"gRPC", rpcClient}} {
			t.Run(path.name, func(t *testing.T) {
				done, err := path.client.Maintenance(ctx, req.ID)
				if err != nil || done.State != bridge.MaintFailed || done.Error != "apply_failed" {
					t.Fatalf("read failed operation: %+v, %v", done, err)
				}
			})
		}
	})

	interfaces := []string{"pwg0", "ptun0"}
	for _, args := range [][]string{{"link", "add", interfaces[0], "type", "wireguard"}, {"tuntap", "add", "dev", interfaces[1], "mode", "tun"}} {
		if output, err := exec.CommandContext(ctx, "ip", args...).CombinedOutput(); err != nil {
			t.Fatalf("ip %v: %v: %s", args, err, output)
		}
	}
	req := bridge.GeoIPRequest{Interfaces: interfaces, Group: "test", SHA256: strings.Repeat("0", 64)}
	_, err = httpClient.GeoIPBlock(ctx, req)
	var httpErr *bridge.HTTPError
	if !errors.As(err, &httpErr) || httpErr.StatusCode != http.StatusNotFound {
		t.Fatalf("HTTP missing GeoIP artifact: %v", err)
	}
	if _, err := rpcClient.GeoIPBlock(ctx, req); status.Code(err) != codes.NotFound {
		t.Fatalf("gRPC missing GeoIP artifact: %v", err)
	}

	first := geoIPFile(t, dir, "198.51.100.10", "2001:db8::10")
	second := geoIPFile(t, dir, "198.51.100.20", "2001:db8::20")
	for i, client := range []*bridge.Client{httpClient, rpcClient} {
		other := []*bridge.Client{rpcClient, httpClient}[i]
		req.SHA256 = first
		initial, err := client.GeoIPBlock(ctx, req)
		if err != nil || len(initial) != 2 {
			t.Fatalf("apply GeoIP: %v, %v", initial, err)
		}
		req.SHA256 = second
		observed, err := other.GeoIPBlock(ctx, req)
		want := []bridge.GeoIPPolicy{
			{Interface: interfaces[0], Active: true, Group: "test", SHA256: second, IPv4: 1, IPv6: 1},
			{Interface: interfaces[1], Active: true, Group: "test", SHA256: second, IPv4: 1, IPv6: 1},
		}
		if err != nil || !reflect.DeepEqual(observed, want) {
			t.Fatalf("replace GeoIP: %v, %v", observed, err)
		}
		got, err := client.GeoIPStatus(ctx, interfaces...)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("read live GeoIP: %v, %v", got, err)
		}
		got, err = client.GeoIPClear(ctx, interfaces...)
		want = []bridge.GeoIPPolicy{{Interface: interfaces[0]}, {Interface: interfaces[1]}}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("clear GeoIP: %v, %v", got, err)
		}
		got, err = other.GeoIPStatus(ctx, interfaces...)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("read cleared GeoIP: %v, %v", got, err)
		}
	}
}

func geoIPFile(t *testing.T, dir string, addresses ...string) string {
	t.Helper()
	field := func(dst []byte, number protowire.Number, contents []byte) []byte {
		return protowire.AppendBytes(protowire.AppendTag(dst, number, protowire.BytesType), contents)
	}
	entry := field(nil, 1, []byte("TEST"))
	for _, address := range addresses {
		ip := netip.MustParseAddr(address)
		cidr := field(nil, 1, ip.AsSlice())
		cidr = protowire.AppendVarint(protowire.AppendTag(cidr, 2, protowire.VarintType), uint64(ip.BitLen()))
		entry = field(entry, 2, cidr)
	}
	data := field(nil, 1, entry)
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	if err := os.WriteFile(filepath.Join(dir, digest+".dat"), data, 0600); err != nil {
		t.Fatal(err)
	}
	return digest
}
