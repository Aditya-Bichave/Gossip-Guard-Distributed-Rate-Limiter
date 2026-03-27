package cache

import (
	"sync/atomic"

	"github.com/adity/gossip-guard/internal/policy"
)

type PolicyCache struct {
	m atomic.Pointer[policy.Matcher]
}

func NewPolicyCache(initial *policy.Matcher) *PolicyCache {
	c := &PolicyCache{}
	if initial != nil {
		c.m.Store(initial)
	}
	return c
}

func (c *PolicyCache) Store(m *policy.Matcher) {
	c.m.Store(m)
}

func (c *PolicyCache) Load() *policy.Matcher {
	return c.m.Load()
}
