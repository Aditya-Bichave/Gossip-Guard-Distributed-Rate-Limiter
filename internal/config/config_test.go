package config

import (
	"testing"
	"time"

	"github.com/adity/gossip-guard/internal/model"
	"github.com/adity/gossip-guard/internal/policy"
)

func TestValidateRejectsUnsafeFailOpen(t *testing.T) {
	t.Parallel()

	cfg := defaultConfig()
	cfg.Degraded.DefaultDecision = model.DegradedFailOpen
	cfg.Degraded.AllowLowRiskOpen = false
	cfg.Policies = []policy.Policy{
		{
			ID:        "global",
			Algorithm: model.AlgorithmFixedWindow,
			Limit:     100,
			Window:    time.Second,
			Match:     policy.Match{TenantID: "*"},
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}
