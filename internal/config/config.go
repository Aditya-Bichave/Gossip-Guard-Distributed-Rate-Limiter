package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/adity/gossip-guard/internal/model"
	"github.com/adity/gossip-guard/internal/policy"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig    `json:"server" yaml:"server"`
	Redis    RedisConfig     `json:"redis" yaml:"redis"`
	Gossip   GossipConfig    `json:"gossip" yaml:"gossip"`
	Degraded DegradedConfig  `json:"degraded" yaml:"degraded"`
	Policies []policy.Policy `json:"policies" yaml:"policies"`
}

type ServerConfig struct {
	NodeID             string                `json:"node_id" yaml:"node_id"`
	GRPCListenAddress  string                `json:"grpc_listen_address" yaml:"grpc_listen_address"`
	AdminListenAddress string                `json:"admin_listen_address" yaml:"admin_listen_address"`
	Mode               model.EnforcementMode `json:"mode" yaml:"mode"`
	Version            string                `json:"version" yaml:"version"`
	Environment        string                `json:"environment" yaml:"environment"`
	Region             string                `json:"region" yaml:"region"`
	Zone               string                `json:"zone" yaml:"zone"`
	RedisTimeout       time.Duration         `json:"redis_timeout" yaml:"redis_timeout"`
	GracefulDrain      time.Duration         `json:"graceful_drain" yaml:"graceful_drain"`
}

type RedisConfig struct {
	Address      string        `json:"address" yaml:"address"`
	Username     string        `json:"username" yaml:"username"`
	Password     string        `json:"password" yaml:"password"`
	DB           int           `json:"db" yaml:"db"`
	KeyPrefix    string        `json:"key_prefix" yaml:"key_prefix"`
	MaxRetries   int           `json:"max_retries" yaml:"max_retries"`
	PoolSize     int           `json:"pool_size" yaml:"pool_size"`
	MinIdleConns int           `json:"min_idle_conns" yaml:"min_idle_conns"`
	DialTimeout  time.Duration `json:"dial_timeout" yaml:"dial_timeout"`
	ReadTimeout  time.Duration `json:"read_timeout" yaml:"read_timeout"`
	WriteTimeout time.Duration `json:"write_timeout" yaml:"write_timeout"`
}

type GossipConfig struct {
	BindAddress      string        `json:"bind_address" yaml:"bind_address"`
	AdvertiseAddress string        `json:"advertise_address" yaml:"advertise_address"`
	BindPort         int           `json:"bind_port" yaml:"bind_port"`
	Join             []string      `json:"join" yaml:"join"`
	ProbeInterval    time.Duration `json:"probe_interval" yaml:"probe_interval"`
	GossipInterval   time.Duration `json:"gossip_interval" yaml:"gossip_interval"`
	PushPullInterval time.Duration `json:"push_pull_interval" yaml:"push_pull_interval"`
	SecretKey        string        `json:"secret_key" yaml:"secret_key"`
}

type DegradedConfig struct {
	DefaultDecision   model.DegradedDecision `json:"default_decision" yaml:"default_decision"`
	AllowLowRiskOpen  bool                   `json:"allow_low_risk_open" yaml:"allow_low_risk_open"`
	EmergencyCapacity uint64                 `json:"emergency_capacity" yaml:"emergency_capacity"`
	EmergencyRefill   uint64                 `json:"emergency_refill_per_sec" yaml:"emergency_refill_per_sec"`
	RedisLatencyShed  time.Duration          `json:"redis_latency_shed" yaml:"redis_latency_shed"`
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	cfg := defaultConfig()
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	for i := range cfg.Policies {
		cfg.Policies[i] = cfg.Policies[i].Normalized()
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.Server.GRPCListenAddress == "" {
		return errors.New("server.grpc_listen_address is required")
	}
	if c.Server.AdminListenAddress == "" {
		return errors.New("server.admin_listen_address is required")
	}
	if c.Server.Mode == "" {
		return errors.New("server.mode is required")
	}
	if c.Redis.Address == "" {
		return errors.New("redis.address is required")
	}
	if c.Redis.KeyPrefix == "" {
		return errors.New("redis.key_prefix is required")
	}
	if len(c.Policies) == 0 {
		return errors.New("at least one policy is required")
	}
	if c.Degraded.DefaultDecision == model.DegradedFailOpen && !c.Degraded.AllowLowRiskOpen {
		return errors.New("global fail-open requires allow_low_risk_open to be true")
	}
	for _, p := range c.Policies {
		if err := p.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func defaultConfig() Config {
	return Config{
		Server: ServerConfig{
			GRPCListenAddress:  ":8081",
			AdminListenAddress: ":8080",
			Mode:               model.ModeStrict,
			Version:            "dev",
			Environment:        "local",
			Region:             "local",
			Zone:               "local-a",
			RedisTimeout:       20 * time.Millisecond,
			GracefulDrain:      30 * time.Second,
		},
		Redis: RedisConfig{
			Address:      "127.0.0.1:6379",
			KeyPrefix:    "gg:v1",
			MaxRetries:   1,
			PoolSize:     64,
			MinIdleConns: 8,
			DialTimeout:  200 * time.Millisecond,
			ReadTimeout:  5 * time.Millisecond,
			WriteTimeout: 5 * time.Millisecond,
		},
		Gossip: GossipConfig{
			BindAddress:      "0.0.0.0",
			AdvertiseAddress: "127.0.0.1",
			BindPort:         7946,
			ProbeInterval:    500 * time.Millisecond,
			GossipInterval:   200 * time.Millisecond,
			PushPullInterval: 10 * time.Second,
		},
		Degraded: DegradedConfig{
			DefaultDecision:   model.DegradedFailClosed,
			AllowLowRiskOpen:  true,
			EmergencyCapacity: 50,
			EmergencyRefill:   10,
			RedisLatencyShed:  100 * time.Millisecond,
		},
	}
}
