package model

import "time"

type Algorithm string

const (
	AlgorithmFixedWindow Algorithm = "fixed_window"
	AlgorithmTokenBucket Algorithm = "token_bucket"
)

type EnforcementMode string

const (
	ModeStrict    EnforcementMode = "strict"
	ModeOptimized EnforcementMode = "optimized"
)

type DegradedDecision string

const (
	DegradedFailClosed DegradedDecision = "fail_closed"
	DegradedFailOpen   DegradedDecision = "fail_open"
	DegradedEmergency  DegradedDecision = "emergency_local_bucket"
)

type Descriptor struct {
	Key   string
	Value string
}

type CheckInput struct {
	TenantID       string
	Service        string
	Route          string
	Method         string
	Principal      string
	SourceIP       string
	Descriptors    []Descriptor
	Cost           uint64
	Now            time.Time
	ShadowOverride bool
	IdempotencyKey string
	Debug          bool
}

type AppliedPolicy struct {
	ID               string
	Algorithm        Algorithm
	Limit            uint64
	Burst            uint64
	RefillPerSecond  uint64
	Window           time.Duration
	Shadow           bool
	ScopeDescription string
	Version          uint64
}

type Decision struct {
	Allowed        bool
	Reason         string
	Remaining      uint64
	RetryAfter     time.Duration
	ResetAt        time.Time
	AppliedPolicy  AppliedPolicy
	ObservedAt     time.Time
	ShadowEnforced bool
	Degraded       bool
	DegradedReason string
	DebugFields    map[string]string
}

type PeerState string

const (
	PeerAlive   PeerState = "alive"
	PeerSuspect PeerState = "suspect"
	PeerDead    PeerState = "dead"
	PeerLeft    PeerState = "left"
)

type PeerInfo struct {
	NodeID      string    `json:"node_id"`
	Address     string    `json:"address"`
	Zone        string    `json:"zone"`
	Region      string    `json:"region"`
	Version     string    `json:"version"`
	ConfigEpoch uint64    `json:"config_epoch"`
	Load        float64   `json:"load"`
	Healthy     bool      `json:"healthy"`
	Draining    bool      `json:"draining"`
	UpdatedAt   time.Time `json:"updated_at"`
	State       PeerState `json:"state"`
}

type HealthSnapshot struct {
	Status      string
	RedisOK     bool
	GossipOK    bool
	ConfigEpoch uint64
	Mode        EnforcementMode
}
