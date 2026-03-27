package adminapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/adity/gossip-guard/internal/cache"
	"github.com/adity/gossip-guard/internal/clock"
	"github.com/adity/gossip-guard/internal/config"
	"github.com/adity/gossip-guard/internal/limiter"
	"github.com/adity/gossip-guard/internal/metrics"
	"github.com/adity/gossip-guard/internal/model"
	"github.com/adity/gossip-guard/internal/policy"
	"github.com/adity/gossip-guard/internal/redisstore"
	"github.com/prometheus/client_golang/prometheus"
)

type fakeRedis struct{}

func (fakeRedis) Ping(ctx context.Context) error {
	_ = ctx
	return nil
}

type fakeEval struct{}

func (fakeEval) Evaluate(ctx context.Context, p policy.Policy, in model.CheckInput, simulate bool) (redisstore.EvalResult, error) {
	_ = ctx
	_ = p
	_ = in
	_ = simulate
	return redisstore.EvalResult{Allowed: true}, nil
}

func TestHealthz(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		Server: config.ServerConfig{
			Mode: model.ModeStrict,
		},
		Redis: config.RedisConfig{KeyPrefix: "gg:v1"},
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
	matcher, err := policy.NewMatcher(cfg.Policies)
	if err != nil {
		t.Fatalf("new matcher: %v", err)
	}
	engine := limiter.NewEngine(cfg, fakeEval{}, cache.NewPolicyCache(matcher), nil, clock.RealClock{})
	server := New(cfg, engine, metricsNewForTest(), fakeRedis{}, cache.NewHotKeyTracker())

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func metricsNewForTest() *metrics.Collector {
	return metrics.New(prometheus.NewRegistry())
}
