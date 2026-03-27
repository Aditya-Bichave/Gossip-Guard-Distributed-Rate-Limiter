package gossip

import (
	"context"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/adity/gossip-guard/internal/config"
	"github.com/adity/gossip-guard/internal/model"
	"github.com/adity/gossip-guard/internal/policy"
)

func TestClusterConverges(t *testing.T) {
	t.Parallel()

	portA := freePort(t)
	portB := freePort(t)

	cfgA := baseTestConfig("node-a", portA, nil)
	clusterA, err := NewCluster(cfgA, 1)
	if err != nil {
		t.Fatalf("cluster A: %v", err)
	}
	t.Cleanup(func() { _ = clusterA.Shutdown() })

	cfgB := baseTestConfig("node-b", portB, []string{fmt.Sprintf("127.0.0.1:%d", portA)})
	clusterB, err := NewCluster(cfgB, 1)
	if err != nil {
		t.Fatalf("cluster B: %v", err)
	}
	t.Cleanup(func() { _ = clusterB.Shutdown() })

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := WaitForPeers(ctx, clusterA, 2); err != nil {
		t.Fatalf("wait for peers A: %v", err)
	}
	if err := WaitForPeers(ctx, clusterB, 2); err != nil {
		t.Fatalf("wait for peers B: %v", err)
	}
}

func baseTestConfig(nodeID string, port int, join []string) config.Config {
	return config.Config{
		Server: config.ServerConfig{
			NodeID:      nodeID,
			Version:     "test",
			Environment: "test",
			Region:      "local",
			Zone:        "local-a",
			Mode:        model.ModeStrict,
		},
		Redis: config.RedisConfig{
			KeyPrefix: "gg:test",
			Address:   "127.0.0.1:6379",
		},
		Gossip: config.GossipConfig{
			BindAddress:      "127.0.0.1",
			AdvertiseAddress: "127.0.0.1",
			BindPort:         port,
			Join:             join,
			ProbeInterval:    100 * time.Millisecond,
			GossipInterval:   100 * time.Millisecond,
			PushPullInterval: time.Second,
		},
		Policies: []policy.Policy{
			{
				ID:        "global",
				Algorithm: model.AlgorithmFixedWindow,
				Limit:     100,
				Window:    time.Second,
				Match:     policy.Match{TenantID: "*"},
			},
		},
	}
}

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}
