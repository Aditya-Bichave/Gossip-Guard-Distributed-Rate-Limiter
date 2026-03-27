package service

import (
	"context"
	"fmt"
	"time"

	gossipguardv1 "github.com/adity/gossip-guard/api/gen/gossipguard/v1"
	"github.com/adity/gossip-guard/internal/cache"
	"github.com/adity/gossip-guard/internal/limiter"
	"github.com/adity/gossip-guard/internal/metrics"
	"github.com/adity/gossip-guard/internal/model"
	"github.com/adity/gossip-guard/internal/policy"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type RedisPinger interface {
	Ping(ctx context.Context) error
}

type GossipGuardService struct {
	gossipguardv1.UnimplementedGossipGuardServer

	engine  *limiter.Engine
	metrics *metrics.Collector
	hotkeys *cache.HotKeyTracker
	redis   RedisPinger
}

func New(engine *limiter.Engine, collector *metrics.Collector, hotkeys *cache.HotKeyTracker, redis RedisPinger) *GossipGuardService {
	return &GossipGuardService{
		engine:  engine,
		metrics: collector,
		hotkeys: hotkeys,
		redis:   redis,
	}
}

func (s *GossipGuardService) Check(ctx context.Context, req *gossipguardv1.CheckRequest) (*gossipguardv1.CheckResponse, error) {
	input, err := fromProto(req)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	start := time.Now()
	decision, err := s.engine.Check(ctx, input)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if s.metrics != nil {
		s.metrics.ObserveDecision(decision)
		s.metrics.ObserveRedisEval(decision.AppliedPolicy.Algorithm, time.Since(start), nil)
		s.metrics.RequestCostTotal.Add(float64(input.Cost))
		if decision.Degraded {
			s.metrics.RedisEvalErrorsTotal.Inc()
		}
	}
	if s.hotkeys != nil && decision.AppliedPolicy.ID != "" {
		s.hotkeys.Observe(decision.AppliedPolicy.ID+":"+input.Principal+":"+input.Route, decision.ObservedAt)
	}
	return toProto(decision), nil
}

func (s *GossipGuardService) CheckBatch(ctx context.Context, req *gossipguardv1.CheckBatchRequest) (*gossipguardv1.CheckBatchResponse, error) {
	resp := &gossipguardv1.CheckBatchResponse{
		Responses: make([]*gossipguardv1.CheckResponse, 0, len(req.Requests)),
	}
	for _, item := range req.Requests {
		r, err := s.Check(ctx, item)
		if err != nil {
			return nil, err
		}
		resp.Responses = append(resp.Responses, r)
	}
	return resp, nil
}

func (s *GossipGuardService) GetPolicy(ctx context.Context, req *gossipguardv1.GetPolicyRequest) (*gossipguardv1.GetPolicyResponse, error) {
	_ = ctx
	p, ok := s.engine.GetPolicy(req.PolicyId)
	if !ok {
		return nil, status.Error(codes.NotFound, "policy not found")
	}
	return &gossipguardv1.GetPolicyResponse{
		Policy: policyToProto(p),
	}, nil
}

func (s *GossipGuardService) ListPeers(ctx context.Context, req *gossipguardv1.ListPeersRequest) (*gossipguardv1.ListPeersResponse, error) {
	_ = ctx
	_ = req
	peers := s.engine.ListPeers()
	resp := &gossipguardv1.ListPeersResponse{
		Peers: make([]*gossipguardv1.Peer, 0, len(peers)),
	}
	for _, peer := range peers {
		resp.Peers = append(resp.Peers, &gossipguardv1.Peer{
			NodeId:          peer.NodeID,
			Address:         peer.Address,
			Zone:            peer.Zone,
			Region:          peer.Region,
			Version:         peer.Version,
			ConfigEpoch:     peer.ConfigEpoch,
			Load:            peer.Load,
			Healthy:         peer.Healthy,
			Draining:        peer.Draining,
			UpdatedAtUnixMs: peer.UpdatedAt.UnixMilli(),
			State:           string(peer.State),
		})
	}
	return resp, nil
}

func (s *GossipGuardService) Health(ctx context.Context, req *gossipguardv1.HealthRequest) (*gossipguardv1.HealthResponse, error) {
	_ = req
	redisOK := true
	if s.redis != nil {
		pingCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
		defer cancel()
		redisOK = s.redis.Ping(pingCtx) == nil
	}
	snapshot := s.engine.Health(redisOK)
	return &gossipguardv1.HealthResponse{
		Status:      snapshot.Status,
		RedisOk:     snapshot.RedisOK,
		GossipOk:    snapshot.GossipOK,
		ConfigEpoch: snapshot.ConfigEpoch,
		Mode:        string(snapshot.Mode),
	}, nil
}

func fromProto(req *gossipguardv1.CheckRequest) (model.CheckInput, error) {
	if req == nil {
		return model.CheckInput{}, fmt.Errorf("request is required")
	}
	descriptors := make([]model.Descriptor, 0, len(req.Descriptors))
	for _, d := range req.Descriptors {
		descriptors = append(descriptors, model.Descriptor{
			Key:   d.Key,
			Value: d.Value,
		})
	}
	now := time.Time{}
	if req.NowUnixMs != 0 {
		now = time.UnixMilli(req.NowUnixMs).UTC()
	}
	return model.CheckInput{
		TenantID:       req.TenantId,
		Service:        req.Service,
		Route:          req.Route,
		Method:         req.Method,
		Principal:      req.Principal,
		SourceIP:       req.SourceIp,
		Descriptors:    descriptors,
		Cost:           req.Cost,
		Now:            now,
		ShadowOverride: req.Shadow,
		IdempotencyKey: req.IdempotencyKey,
		Debug:          req.Debug,
	}, nil
}

func toProto(decision model.Decision) *gossipguardv1.CheckResponse {
	debug := map[string]string{}
	for k, v := range decision.DebugFields {
		debug[k] = v
	}
	return &gossipguardv1.CheckResponse{
		Allowed:          decision.Allowed,
		Reason:           decision.Reason,
		Remaining:        decision.Remaining,
		RetryAfterMs:     uint64(decision.RetryAfter.Milliseconds()),
		ResetAtUnixMs:    decision.ResetAt.UnixMilli(),
		AppliedPolicy:    appliedPolicyToProto(decision.AppliedPolicy),
		ObservedAtUnixMs: decision.ObservedAt.UnixMilli(),
		ShadowEnforced:   decision.ShadowEnforced,
		Degraded:         decision.Degraded,
		DegradedReason:   decision.DegradedReason,
		Debug:            debug,
	}
}

func appliedPolicyToProto(p model.AppliedPolicy) *gossipguardv1.AppliedPolicy {
	if p.ID == "" {
		return nil
	}
	return &gossipguardv1.AppliedPolicy{
		Id:               p.ID,
		Algorithm:        string(p.Algorithm),
		Limit:            p.Limit,
		Burst:            p.Burst,
		RefillRatePerSec: p.RefillPerSecond,
		WindowMs:         uint64(p.Window.Milliseconds()),
		Shadow:           p.Shadow,
		Scope:            p.ScopeDescription,
		Version:          p.Version,
	}
}

func policyToProto(p policy.Policy) *gossipguardv1.AppliedPolicy {
	return &gossipguardv1.AppliedPolicy{
		Id:               p.ID,
		Algorithm:        string(p.Algorithm),
		Limit:            p.Limit,
		Burst:            p.Burst,
		RefillRatePerSec: p.RefillPerSecond,
		WindowMs:         uint64(p.Window.Milliseconds()),
		Shadow:           p.Shadow || p.DryRun,
		Scope:            p.ScopeDescription(),
		Version:          p.Version,
	}
}
