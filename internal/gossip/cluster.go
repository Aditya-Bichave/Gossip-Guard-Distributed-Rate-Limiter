package gossip

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/adity/gossip-guard/internal/config"
	"github.com/adity/gossip-guard/internal/model"
	"github.com/hashicorp/memberlist"
)

type Metadata struct {
	NodeID      string  `json:"node_id"`
	Address     string  `json:"address"`
	Zone        string  `json:"zone"`
	Region      string  `json:"region"`
	Version     string  `json:"version"`
	ConfigEpoch uint64  `json:"config_epoch"`
	Load        float64 `json:"load"`
	Healthy     bool    `json:"healthy"`
	Draining    bool    `json:"draining"`
	UpdatedAt   int64   `json:"updated_at_unix_ms"`
}

type Cluster struct {
	meta Metadata

	mu    sync.RWMutex
	peers map[string]model.PeerInfo

	list *memberlist.Memberlist
}

func NewCluster(cfg config.Config, epoch uint64) (*Cluster, error) {
	c := &Cluster{
		meta: Metadata{
			NodeID:      cfg.Server.NodeID,
			Address:     fmt.Sprintf("%s:%d", cfg.Gossip.AdvertiseAddress, cfg.Gossip.BindPort),
			Zone:        cfg.Server.Zone,
			Region:      cfg.Server.Region,
			Version:     cfg.Server.Version,
			ConfigEpoch: epoch,
			Healthy:     true,
			UpdatedAt:   time.Now().UTC().UnixMilli(),
		},
		peers: make(map[string]model.PeerInfo),
	}

	mlCfg := memberlist.DefaultLANConfig()
	mlCfg.Name = cfg.Server.NodeID
	mlCfg.BindAddr = cfg.Gossip.BindAddress
	mlCfg.AdvertiseAddr = cfg.Gossip.AdvertiseAddress
	mlCfg.BindPort = cfg.Gossip.BindPort
	mlCfg.GossipInterval = cfg.Gossip.GossipInterval
	mlCfg.ProbeInterval = cfg.Gossip.ProbeInterval
	mlCfg.PushPullInterval = cfg.Gossip.PushPullInterval
	mlCfg.Delegate = c
	mlCfg.Events = c

	list, err := memberlist.Create(mlCfg)
	if err != nil {
		return nil, err
	}
	c.list = list
	c.upsert(c.meta.NodeID, c.meta, model.PeerAlive)

	if len(cfg.Gossip.Join) > 0 {
		go func() {
			for range 5 {
				if _, joinErr := list.Join(cfg.Gossip.Join); joinErr == nil {
					return
				}
				time.Sleep(500 * time.Millisecond)
			}
		}()
	}
	return c, nil
}

func (c *Cluster) Shutdown() error {
	if c.list == nil {
		return nil
	}
	return c.list.Shutdown()
}

func (c *Cluster) List() []model.PeerInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()

	out := make([]model.PeerInfo, 0, len(c.peers))
	for _, peer := range c.peers {
		out = append(out, peer)
	}
	return out
}

func (c *Cluster) Healthy() bool {
	if c.list == nil {
		return true
	}
	return c.list.NumMembers() > 0
}

func (c *Cluster) SetLoad(load float64) {
	c.mu.Lock()
	c.meta.Load = load
	c.meta.UpdatedAt = time.Now().UTC().UnixMilli()
	c.mu.Unlock()
}

func (c *Cluster) SetDraining(draining bool) {
	c.mu.Lock()
	c.meta.Draining = draining
	c.meta.UpdatedAt = time.Now().UTC().UnixMilli()
	c.mu.Unlock()
}

func (c *Cluster) UpdateConfigEpoch(epoch uint64) {
	c.mu.Lock()
	c.meta.ConfigEpoch = epoch
	c.meta.UpdatedAt = time.Now().UTC().UnixMilli()
	c.mu.Unlock()
}

func (c *Cluster) NodeMeta(limit int) []byte {
	c.mu.RLock()
	defer c.mu.RUnlock()
	data, _ := json.Marshal(c.meta)
	if len(data) > limit {
		return data[:limit]
	}
	return data
}

func (c *Cluster) NotifyMsg([]byte) {}

func (c *Cluster) GetBroadcasts(_, _ int) [][]byte {
	return nil
}

func (c *Cluster) LocalState(join bool) []byte {
	_ = join
	c.mu.RLock()
	defer c.mu.RUnlock()
	data, _ := json.Marshal(c.meta)
	return data
}

func (c *Cluster) MergeRemoteState(buf []byte, join bool) {
	_ = join
	meta := Metadata{}
	if err := json.Unmarshal(buf, &meta); err != nil {
		return
	}
	c.upsert(meta.NodeID, meta, model.PeerAlive)
}

func (c *Cluster) NotifyJoin(node *memberlist.Node) {
	c.observeNode(node, model.PeerAlive)
}

func (c *Cluster) NotifyLeave(node *memberlist.Node) {
	c.observeNode(node, model.PeerLeft)
}

func (c *Cluster) NotifyUpdate(node *memberlist.Node) {
	c.observeNode(node, model.PeerAlive)
}

func (c *Cluster) observeNode(node *memberlist.Node, state model.PeerState) {
	meta := Metadata{}
	if len(node.Meta) > 0 {
		_ = json.Unmarshal(node.Meta, &meta)
	}
	if meta.Address == "" {
		meta.Address = net.JoinHostPort(node.Addr.String(), fmt.Sprintf("%d", node.Port))
	}
	if meta.NodeID == "" {
		meta.NodeID = node.Name
	}
	c.upsert(meta.NodeID, meta, state)
}

func (c *Cluster) upsert(nodeID string, meta Metadata, state model.PeerState) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.peers[nodeID] = model.PeerInfo{
		NodeID:      nodeID,
		Address:     meta.Address,
		Zone:        meta.Zone,
		Region:      meta.Region,
		Version:     meta.Version,
		ConfigEpoch: meta.ConfigEpoch,
		Load:        meta.Load,
		Healthy:     meta.Healthy,
		Draining:    meta.Draining,
		UpdatedAt:   time.UnixMilli(meta.UpdatedAt).UTC(),
		State:       state,
	}
}

func WaitForPeers(ctx context.Context, provider interface{ List() []model.PeerInfo }, expected int) error {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		if len(provider.List()) >= expected {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
