package policy

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/adity/gossip-guard/internal/model"
)

type Policy struct {
	ID              string            `json:"id" yaml:"id"`
	Version         uint64            `json:"version" yaml:"version"`
	Match           Match             `json:"match" yaml:"match"`
	Algorithm       model.Algorithm   `json:"algorithm" yaml:"algorithm"`
	Limit           uint64            `json:"limit" yaml:"limit"`
	Window          time.Duration     `json:"window" yaml:"window"`
	Burst           uint64            `json:"burst" yaml:"burst"`
	RefillPerSecond uint64            `json:"refill_per_second" yaml:"refill_per_second"`
	Shadow          bool              `json:"shadow" yaml:"shadow"`
	DryRun          bool              `json:"dry_run" yaml:"dry_run"`
	LowRisk         bool              `json:"low_risk" yaml:"low_risk"`
	Metadata        map[string]string `json:"metadata" yaml:"metadata"`
}

type Match struct {
	TenantID    string            `json:"tenant_id" yaml:"tenant_id"`
	Service     string            `json:"service" yaml:"service"`
	Route       string            `json:"route" yaml:"route"`
	Method      string            `json:"method" yaml:"method"`
	Principal   string            `json:"principal" yaml:"principal"`
	SourceIP    string            `json:"source_ip" yaml:"source_ip"`
	Descriptors map[string]string `json:"descriptors" yaml:"descriptors"`
}

type Matcher struct {
	policies []Policy
}

func NewMatcher(policies []Policy) (*Matcher, error) {
	if len(policies) == 0 {
		return nil, errors.New("at least one policy is required")
	}
	copied := make([]Policy, 0, len(policies))
	for _, raw := range policies {
		p := raw.Normalized()
		if err := p.Validate(); err != nil {
			return nil, fmt.Errorf("policy %s: %w", p.ID, err)
		}
		copied = append(copied, p)
	}
	sort.SliceStable(copied, func(i, j int) bool {
		if copied[i].specificity() == copied[j].specificity() {
			return copied[i].ID < copied[j].ID
		}
		return copied[i].specificity() > copied[j].specificity()
	})
	return &Matcher{policies: copied}, nil
}

func (p Policy) Normalized() Policy {
	if p.Burst == 0 {
		p.Burst = p.Limit
	}
	return p
}

func (m *Matcher) Match(in model.CheckInput) (Policy, bool) {
	for _, p := range m.policies {
		if p.matches(in) {
			return p, true
		}
	}
	return Policy{}, false
}

func (m *Matcher) Get(id string) (Policy, bool) {
	for _, p := range m.policies {
		if p.ID == id {
			return p, true
		}
	}
	return Policy{}, false
}

func (m *Matcher) All() []Policy {
	return append([]Policy(nil), m.policies...)
}

func (p Policy) Validate() error {
	if p.ID == "" {
		return errors.New("id is required")
	}
	if p.Limit == 0 {
		return errors.New("limit must be greater than zero")
	}
	switch p.Algorithm {
	case model.AlgorithmFixedWindow:
		if p.Window <= 0 {
			return errors.New("window must be greater than zero for fixed window")
		}
	case model.AlgorithmTokenBucket:
		if p.RefillPerSecond == 0 {
			return errors.New("refill_per_second must be greater than zero for token bucket")
		}
		if p.Burst < p.Limit {
			return errors.New("burst must be greater than or equal to limit for token bucket")
		}
	default:
		return fmt.Errorf("unsupported algorithm %q", p.Algorithm)
	}
	return nil
}

func (p Policy) ScopeDescription() string {
	fields := []string{}
	appendScope := func(name, value string) {
		if value != "" && value != "*" {
			fields = append(fields, name+"="+value)
		}
	}
	appendScope("tenant", p.Match.TenantID)
	appendScope("service", p.Match.Service)
	appendScope("route", p.Match.Route)
	appendScope("method", p.Match.Method)
	appendScope("principal", p.Match.Principal)
	appendScope("source_ip", p.Match.SourceIP)
	keys := make([]string, 0, len(p.Match.Descriptors))
	for k := range p.Match.Descriptors {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fields = append(fields, fmt.Sprintf("desc[%s]=%s", k, p.Match.Descriptors[k]))
	}
	if len(fields) == 0 {
		return "global"
	}
	return strings.Join(fields, ",")
}

func (p Policy) matches(in model.CheckInput) bool {
	if !matchField(p.Match.TenantID, in.TenantID) ||
		!matchField(p.Match.Service, in.Service) ||
		!matchField(p.Match.Route, in.Route) ||
		!matchField(p.Match.Method, in.Method) ||
		!matchField(p.Match.Principal, in.Principal) ||
		!matchField(p.Match.SourceIP, in.SourceIP) {
		return false
	}

	if len(p.Match.Descriptors) == 0 {
		return true
	}
	lookup := make(map[string]string, len(in.Descriptors))
	for _, d := range in.Descriptors {
		lookup[d.Key] = d.Value
	}
	for key, value := range p.Match.Descriptors {
		if !matchField(value, lookup[key]) {
			return false
		}
	}
	return true
}

func (p Policy) specificity() int {
	score := 0
	for _, value := range []string{
		p.Match.TenantID,
		p.Match.Service,
		p.Match.Route,
		p.Match.Method,
		p.Match.Principal,
		p.Match.SourceIP,
	} {
		if value != "" && value != "*" {
			score++
		}
	}
	score += len(p.Match.Descriptors)
	return score
}

func matchField(pattern, value string) bool {
	switch pattern {
	case "", "*":
		return true
	default:
		return strings.EqualFold(pattern, value)
	}
}
