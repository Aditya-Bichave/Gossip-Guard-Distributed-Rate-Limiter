package policy

import (
	"testing"
	"time"

	"github.com/adity/gossip-guard/internal/model"
)

func TestMatcherPrefersMoreSpecificPolicy(t *testing.T) {
	t.Parallel()

	matcher, err := NewMatcher([]Policy{
		{
			ID:        "global",
			Algorithm: model.AlgorithmFixedWindow,
			Limit:     1000,
			Window:    time.Minute,
			Match:     Match{TenantID: "*"},
		},
		{
			ID:              "login",
			Algorithm:       model.AlgorithmTokenBucket,
			Limit:           20,
			Burst:           40,
			RefillPerSecond: 1,
			Match: Match{
				Route:  "/v1/login",
				Method: "POST",
			},
		},
	})
	if err != nil {
		t.Fatalf("new matcher: %v", err)
	}

	got, ok := matcher.Match(model.CheckInput{
		Route:  "/v1/login",
		Method: "POST",
	})
	if !ok {
		t.Fatal("expected a policy match")
	}
	if got.ID != "login" {
		t.Fatalf("expected login policy, got %s", got.ID)
	}
}

func TestValidateRejectsBadTokenBucket(t *testing.T) {
	t.Parallel()

	err := (Policy{
		ID:              "bad",
		Algorithm:       model.AlgorithmTokenBucket,
		Limit:           10,
		Burst:           5,
		RefillPerSecond: 0,
	}).Validate()
	if err == nil {
		t.Fatal("expected validation error")
	}
}
