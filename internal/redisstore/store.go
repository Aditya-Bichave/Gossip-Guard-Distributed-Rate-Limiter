package redisstore

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/adity/gossip-guard/internal/algorithms"
	"github.com/adity/gossip-guard/internal/model"
	"github.com/adity/gossip-guard/internal/policy"
	"github.com/redis/go-redis/v9"
)

type EvalResult struct {
	Allowed      bool
	Remaining    uint64
	RetryAfter   time.Duration
	ResetAt      time.Time
	CurrentValue uint64
}

type Store struct {
	client    redis.UniversalClient
	keyPrefix string
	mu        sync.Mutex
	scripts   map[string]*scriptBundle
}

func New(client redis.UniversalClient, keyPrefix string) (*Store, error) {
	if client == nil {
		return nil, errors.New("redis client is required")
	}
	s := &Store{
		client:    client,
		keyPrefix: keyPrefix,
		scripts:   make(map[string]*scriptBundle, 2),
	}
	for _, name := range []string{"fixed_window", "token_bucket"} {
		src, err := loadScriptSource(name)
		if err != nil {
			return nil, err
		}
		s.scripts[name] = &scriptBundle{Name: name, Source: src}
	}
	return s, nil
}

func (s *Store) Warm(ctx context.Context) error {
	for _, name := range []string{"fixed_window", "token_bucket"} {
		if _, err := s.ensureLoaded(ctx, name); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}

func (s *Store) Evaluate(ctx context.Context, p policy.Policy, in model.CheckInput, simulate bool) (EvalResult, error) {
	now := in.Now.UTC()
	if in.Cost == 0 {
		in.Cost = 1
	}
	switch p.Algorithm {
	case model.AlgorithmFixedWindow:
		key := algorithms.FixedWindowKey(s.keyPrefix, p, in, now)
		values, err := s.run(ctx, "fixed_window", []string{key}, []any{
			now.UnixMilli(),
			p.Window.Milliseconds(),
			p.Limit,
			in.Cost,
			boolToInt(simulate),
		})
		if err != nil {
			return EvalResult{}, err
		}
		return decodeResult(values, now), nil
	case model.AlgorithmTokenBucket:
		key := algorithms.TokenBucketKey(s.keyPrefix, p, in)
		ttl := tokenBucketTTL(p)
		values, err := s.run(ctx, "token_bucket", []string{key}, []any{
			now.UnixMilli(),
			p.Burst,
			p.RefillPerSecond,
			in.Cost,
			boolToInt(simulate),
			ttl.Milliseconds(),
		})
		if err != nil {
			return EvalResult{}, err
		}
		return decodeResult(values, now), nil
	default:
		return EvalResult{}, fmt.Errorf("unsupported algorithm %q", p.Algorithm)
	}
}

func (s *Store) run(ctx context.Context, name string, keys []string, args []any) ([]any, error) {
	sha, err := s.ensureLoaded(ctx, name)
	if err != nil {
		return nil, err
	}
	cmd := s.client.EvalSha(ctx, sha, keys, args...)
	values, err := cmd.Result()
	if err == nil {
		return toSlice(values)
	}
	if !strings.Contains(err.Error(), "NOSCRIPT") {
		return nil, err
	}
	sha, err = s.reload(ctx, name)
	if err != nil {
		return nil, err
	}
	values, err = s.client.EvalSha(ctx, sha, keys, args...).Result()
	if err != nil {
		return nil, err
	}
	return toSlice(values)
}

func (s *Store) ensureLoaded(ctx context.Context, name string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	bundle, ok := s.scripts[name]
	if !ok {
		return "", fmt.Errorf("unknown script %s", name)
	}
	if bundle.Loaded && bundle.SHA != "" {
		return bundle.SHA, nil
	}
	sha, err := s.client.ScriptLoad(ctx, bundle.Source).Result()
	if err != nil {
		return "", err
	}
	bundle.SHA = sha
	bundle.Loaded = true
	return sha, nil
}

func (s *Store) reload(ctx context.Context, name string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	bundle := s.scripts[name]
	sha, err := s.client.ScriptLoad(ctx, bundle.Source).Result()
	if err != nil {
		return "", err
	}
	bundle.SHA = sha
	bundle.Loaded = true
	return sha, nil
}

func decodeResult(values []any, now time.Time) EvalResult {
	return EvalResult{
		Allowed:      asInt64(values[0]) == 1,
		Remaining:    uint64(asInt64(values[1])),
		RetryAfter:   time.Duration(asInt64(values[2])) * time.Millisecond,
		ResetAt:      time.UnixMilli(asInt64(values[3])).UTC(),
		CurrentValue: uint64(asInt64(values[4])),
	}
}

func tokenBucketTTL(p policy.Policy) time.Duration {
	if p.RefillPerSecond == 0 {
		return time.Minute
	}
	msToFull := int64((p.Burst * 1000) / p.RefillPerSecond)
	if msToFull < 1000 {
		msToFull = 1000
	}
	return time.Duration(msToFull*2) * time.Millisecond
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func toSlice(v any) ([]any, error) {
	values, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("unexpected redis result type %T", v)
	}
	if len(values) < 5 {
		return nil, fmt.Errorf("unexpected redis result length %d", len(values))
	}
	return values, nil
}

func asInt64(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case uint64:
		return int64(n)
	case string:
		var parsed int64
		fmt.Sscan(n, &parsed)
		return parsed
	default:
		return 0
	}
}
