package limiter

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/adity/gossip-guard/internal/algorithms"
	"github.com/adity/gossip-guard/internal/cache"
	"github.com/adity/gossip-guard/internal/clock"
	"github.com/adity/gossip-guard/internal/config"
	"github.com/adity/gossip-guard/internal/model"
	"github.com/adity/gossip-guard/internal/policy"
	"github.com/adity/gossip-guard/internal/redisstore"
	"github.com/adity/gossip-guard/internal/resilience"
)

type PeerProvider interface {
	List() []model.PeerInfo
	Healthy() bool
}

type Evaluator interface {
	Evaluate(ctx context.Context, p policy.Policy, in model.CheckInput, simulate bool) (redisstore.EvalResult, error)
}

type Engine struct {
	store           Evaluator
	policies        *cache.PolicyCache
	cfg             config.Config
	clock           clock.Clock
	peers           PeerProvider
	emergencyBucket *resilience.EmergencyBucket
}

func NewEngine(cfg config.Config, store Evaluator, policies *cache.PolicyCache, peers PeerProvider, clk clock.Clock) *Engine {
	if clk == nil {
		clk = clock.RealClock{}
	}
	return &Engine{
		store:           store,
		policies:        policies,
		cfg:             cfg,
		clock:           clk,
		peers:           peers,
		emergencyBucket: resilience.NewEmergencyBucket(cfg.Degraded.EmergencyCapacity, cfg.Degraded.EmergencyRefill),
	}
}

func (e *Engine) Check(ctx context.Context, in model.CheckInput) (model.Decision, error) {
	if in.Cost == 0 {
		in.Cost = 1
	}
	if in.Now.IsZero() {
		in.Now = e.clock.Now()
	}
	matcher := e.policies.Load()
	if matcher == nil {
		return model.Decision{}, errors.New("policy cache is empty")
	}

	p, ok := matcher.Match(in)
	if !ok {
		return model.Decision{
			Allowed:    true,
			Reason:     "no_policy",
			ObservedAt: in.Now,
		}, nil
	}

	shadow := in.ShadowOverride || p.Shadow || p.DryRun
	result, err := e.store.Evaluate(ctx, p, in, shadow)
	if err != nil {
		return e.handleDegraded(p, in, err), nil
	}

	allowed := result.Allowed
	reason := "allowed"
	if !allowed {
		reason = "rate_limited"
	}
	if shadow && !allowed {
		allowed = true
		reason = "shadow_would_deny"
	}

	debug := map[string]string{}
	if in.Debug {
		debug["current_value"] = fmt.Sprintf("%d", result.CurrentValue)
		debug["policy_scope"] = p.ScopeDescription()
	}

	return model.Decision{
		Allowed:        allowed,
		Reason:         reason,
		Remaining:      result.Remaining,
		RetryAfter:     result.RetryAfter,
		ResetAt:        result.ResetAt,
		AppliedPolicy:  appliedPolicyFrom(p),
		ObservedAt:     in.Now.UTC(),
		ShadowEnforced: shadow,
		DebugFields:    debug,
	}, nil
}

func (e *Engine) GetPolicy(id string) (policy.Policy, bool) {
	matcher := e.policies.Load()
	if matcher == nil {
		return policy.Policy{}, false
	}
	return matcher.Get(id)
}

func (e *Engine) ListPeers() []model.PeerInfo {
	if e.peers == nil {
		return nil
	}
	return e.peers.List()
}

func (e *Engine) Health(redisOK bool) model.HealthSnapshot {
	var gossipOK bool
	if e.peers == nil {
		gossipOK = true
	} else {
		gossipOK = e.peers.Healthy()
	}
	return model.HealthSnapshot{
		Status:      "ok",
		RedisOK:     redisOK,
		GossipOK:    gossipOK,
		ConfigEpoch: configEpoch(e.policies.Load()),
		Mode:        e.cfg.Server.Mode,
	}
}

func (e *Engine) handleDegraded(p policy.Policy, in model.CheckInput, cause error) model.Decision {
	reason := fmt.Sprintf("redis_error:%v", cause)
	switch e.cfg.Degraded.DefaultDecision {
	case model.DegradedFailOpen:
		if !p.LowRisk && !e.cfg.Degraded.AllowLowRiskOpen {
			return deniedDegraded(p, in.Now, reason)
		}
		return allowedDegraded(p, in.Now, reason, "fail_open")
	case model.DegradedEmergency:
		key := emergencyKey(e.cfg.Redis.KeyPrefix, p, in)
		allowed, remaining, retryAfter := e.emergencyBucket.Take(key, in.Now, in.Cost)
		if allowed {
			return model.Decision{
				Allowed:        true,
				Reason:         "emergency_local_bucket",
				Remaining:      remaining,
				RetryAfter:     retryAfter,
				ResetAt:        in.Now.Add(retryAfter),
				AppliedPolicy:  appliedPolicyFrom(p),
				ObservedAt:     in.Now.UTC(),
				ShadowEnforced: false,
				Degraded:       true,
				DegradedReason: reason,
			}
		}
		return model.Decision{
			Allowed:        false,
			Reason:         "emergency_local_bucket_denied",
			Remaining:      remaining,
			RetryAfter:     retryAfter,
			ResetAt:        in.Now.Add(retryAfter),
			AppliedPolicy:  appliedPolicyFrom(p),
			ObservedAt:     in.Now.UTC(),
			Degraded:       true,
			DegradedReason: reason,
		}
	default:
		return deniedDegraded(p, in.Now, reason)
	}
}

func deniedDegraded(p policy.Policy, now time.Time, reason string) model.Decision {
	return model.Decision{
		Allowed:        false,
		Reason:         "degraded_fail_closed",
		AppliedPolicy:  appliedPolicyFrom(p),
		ObservedAt:     now.UTC(),
		Degraded:       true,
		DegradedReason: reason,
	}
}

func allowedDegraded(p policy.Policy, now time.Time, reason, mode string) model.Decision {
	return model.Decision{
		Allowed:        true,
		Reason:         mode,
		AppliedPolicy:  appliedPolicyFrom(p),
		ObservedAt:     now.UTC(),
		Degraded:       true,
		DegradedReason: reason,
	}
}

func appliedPolicyFrom(p policy.Policy) model.AppliedPolicy {
	return model.AppliedPolicy{
		ID:               p.ID,
		Algorithm:        p.Algorithm,
		Limit:            p.Limit,
		Burst:            p.Burst,
		RefillPerSecond:  p.RefillPerSecond,
		Window:           p.Window,
		Shadow:           p.Shadow || p.DryRun,
		ScopeDescription: p.ScopeDescription(),
		Version:          p.Version,
	}
}

func emergencyKey(prefix string, p policy.Policy, in model.CheckInput) string {
	switch p.Algorithm {
	case model.AlgorithmFixedWindow:
		return algorithms.FixedWindowKey(prefix+":emergency", p, in, in.Now)
	default:
		return algorithms.TokenBucketKey(prefix+":emergency", p, in)
	}
}

func configEpoch(matcher *policy.Matcher) uint64 {
	if matcher == nil {
		return 0
	}
	var epoch uint64
	for _, p := range matcher.All() {
		if p.Version > epoch {
			epoch = p.Version
		}
	}
	return epoch
}
