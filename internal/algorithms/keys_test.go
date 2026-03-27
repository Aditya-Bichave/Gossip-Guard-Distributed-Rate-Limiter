package algorithms

import (
	"testing"
	"time"

	"github.com/adity/gossip-guard/internal/model"
	"github.com/adity/gossip-guard/internal/policy"
)

func TestKeysAreDeterministic(t *testing.T) {
	t.Parallel()

	p := policy.Policy{
		ID:        "policy-a",
		Algorithm: model.AlgorithmFixedWindow,
		Limit:     10,
		Window:    time.Minute,
		Match: policy.Match{
			TenantID: "*",
		},
	}
	now := time.Unix(0, 0).UTC()
	in := model.CheckInput{
		TenantID:  "Tenant-A",
		Service:   "gateway",
		Route:     "/v1/items",
		Method:    "GET",
		Principal: "user-1",
		Descriptors: []model.Descriptor{
			{Key: "route_class", Value: "read"},
			{Key: "plan", Value: "gold"},
		},
	}

	first := FixedWindowKey("gg:v1", p, in, now)
	second := FixedWindowKey("gg:v1", p, in, now)
	if first != second {
		t.Fatalf("expected deterministic key, got %q and %q", first, second)
	}

	tb := TokenBucketKey("gg:v1", policy.Policy{
		ID:              "policy-b",
		Algorithm:       model.AlgorithmTokenBucket,
		Limit:           20,
		Burst:           40,
		RefillPerSecond: 5,
		Match: policy.Match{
			Route: "/v1/login",
		},
	}, in)
	if tb == "" {
		t.Fatal("expected token bucket key to be populated")
	}
}
