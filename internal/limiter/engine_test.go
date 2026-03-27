package limiter

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/adity/gossip-guard/internal/cache"
	"github.com/adity/gossip-guard/internal/clock"
	"github.com/adity/gossip-guard/internal/config"
	"github.com/adity/gossip-guard/internal/model"
	"github.com/adity/gossip-guard/internal/policy"
	"github.com/adity/gossip-guard/internal/redisstore"
)

type fakeEvaluator struct {
	result redisstore.EvalResult
	err    error
}

func (f fakeEvaluator) Evaluate(ctx context.Context, p policy.Policy, in model.CheckInput, simulate bool) (redisstore.EvalResult, error) {
	_ = ctx
	_ = p
	_ = in
	_ = simulate
	return f.result, f.err
}

func TestShadowPolicyReturnsAllowWhenWouldDeny(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		Server: config.ServerConfig{Mode: model.ModeStrict},
		Redis:  config.RedisConfig{KeyPrefix: "gg:v1"},
		Degraded: config.DegradedConfig{
			DefaultDecision: model.DegradedFailClosed,
		},
	}
	matcher, err := policy.NewMatcher([]policy.Policy{
		{
			ID:        "shadow",
			Algorithm: model.AlgorithmFixedWindow,
			Limit:     10,
			Window:    time.Second,
			Shadow:    true,
			Match:     policy.Match{TenantID: "*"},
		},
	})
	if err != nil {
		t.Fatalf("new matcher: %v", err)
	}

	engine := NewEngine(cfg, fakeEvaluator{
		result: redisstore.EvalResult{
			Allowed:    false,
			Remaining:  0,
			RetryAfter: time.Second,
			ResetAt:    time.UnixMilli(2000).UTC(),
		},
	}, cache.NewPolicyCache(matcher), nil, clock.FixedClock{T: time.UnixMilli(1000)})

	decision, err := engine.Check(context.Background(), model.CheckInput{TenantID: "tenant-a"})
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if !decision.Allowed || !decision.ShadowEnforced {
		t.Fatalf("expected shadow allow, got %+v", decision)
	}
}

func TestEmergencyFallback(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		Server: config.ServerConfig{Mode: model.ModeStrict},
		Redis:  config.RedisConfig{KeyPrefix: "gg:v1"},
		Degraded: config.DegradedConfig{
			DefaultDecision:   model.DegradedEmergency,
			EmergencyCapacity: 2,
			EmergencyRefill:   1,
		},
	}
	matcher, err := policy.NewMatcher([]policy.Policy{
		{
			ID:        "global",
			Algorithm: model.AlgorithmFixedWindow,
			Limit:     100,
			Window:    time.Second,
			Match:     policy.Match{TenantID: "*"},
		},
	})
	if err != nil {
		t.Fatalf("new matcher: %v", err)
	}

	engine := NewEngine(cfg, fakeEvaluator{err: errors.New("redis down")}, cache.NewPolicyCache(matcher), nil, clock.FixedClock{T: time.UnixMilli(1000)})

	decision, err := engine.Check(context.Background(), model.CheckInput{TenantID: "tenant-a"})
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if !decision.Allowed || !decision.Degraded {
		t.Fatalf("expected degraded allow, got %+v", decision)
	}
}
