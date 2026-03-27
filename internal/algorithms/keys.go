package algorithms

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/adity/gossip-guard/internal/model"
	"github.com/adity/gossip-guard/internal/policy"
)

func FixedWindowKey(prefix string, p policy.Policy, in model.CheckInput, now time.Time) string {
	windowStart := now.UTC().UnixMilli() / p.Window.Milliseconds()
	return fmt.Sprintf("%s:fw:%s:%s:%d", prefix, p.ID, scopeHash(in, p), windowStart)
}

func TokenBucketKey(prefix string, p policy.Policy, in model.CheckInput) string {
	return fmt.Sprintf("%s:tb:%s:%s", prefix, p.ID, scopeHash(in, p))
}

func scopeHash(in model.CheckInput, p policy.Policy) string {
	parts := []string{
		"tenant=" + normalizeScopeValue(in.TenantID),
		"service=" + normalizeScopeValue(in.Service),
		"route=" + normalizeScopeValue(in.Route),
		"method=" + normalizeScopeValue(in.Method),
		"principal=" + normalizeScopeValue(in.Principal),
		"source_ip=" + normalizeScopeValue(in.SourceIP),
	}
	descriptorKeys := make([]string, 0, len(in.Descriptors))
	values := make(map[string]string, len(in.Descriptors))
	for _, d := range in.Descriptors {
		descriptorKeys = append(descriptorKeys, d.Key)
		values[d.Key] = d.Value
	}
	sort.Strings(descriptorKeys)
	for _, key := range descriptorKeys {
		parts = append(parts, fmt.Sprintf("desc:%s=%s", normalizeScopeValue(key), normalizeScopeValue(values[key])))
	}
	raw := strings.Join(parts, "|")
	sum := sha1.Sum([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func normalizeScopeValue(v string) string {
	if v == "" {
		return "_"
	}
	v = strings.TrimSpace(strings.ToLower(v))
	v = strings.ReplaceAll(v, " ", "_")
	return v
}
