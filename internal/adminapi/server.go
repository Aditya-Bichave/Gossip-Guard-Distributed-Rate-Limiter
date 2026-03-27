package adminapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/adity/gossip-guard/internal/cache"
	"github.com/adity/gossip-guard/internal/config"
	"github.com/adity/gossip-guard/internal/limiter"
	"github.com/adity/gossip-guard/internal/metrics"
)

type RedisPinger interface {
	Ping(ctx context.Context) error
}

type Server struct {
	cfg     config.Config
	engine  *limiter.Engine
	metrics *metrics.Collector
	redis   RedisPinger
	hotkeys *cache.HotKeyTracker
}

func New(cfg config.Config, engine *limiter.Engine, collector *metrics.Collector, redis RedisPinger, hotkeys *cache.HotKeyTracker) *Server {
	return &Server{
		cfg:     cfg,
		engine:  engine,
		metrics: collector,
		redis:   redis,
		hotkeys: hotkeys,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/metrics", s.metrics.Handler())
	mux.HandleFunc("/healthz", s.healthz)
	mux.HandleFunc("/readyz", s.readyz)
	mux.HandleFunc("/debug/peers", s.peers)
	mux.HandleFunc("/debug/policies", s.policies)
	mux.HandleFunc("/debug/hotkeys", s.hotkeysHandler)
	mux.HandleFunc("/debug/config", s.configDump)
	return mux
}

func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 100*time.Millisecond)
	defer cancel()
	redisOK := s.redis == nil || s.redis.Ping(ctx) == nil
	status := http.StatusOK
	if !redisOK {
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, map[string]any{
		"status":   "ok",
		"redis_ok": redisOK,
		"mode":     s.cfg.Server.Mode,
	})
}

func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	s.healthz(w, r)
}

func (s *Server) peers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.engine.ListPeers())
}

func (s *Server) policies(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id != "" {
		p, ok := s.engine.GetPolicy(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "policy not found"})
			return
		}
		writeJSON(w, http.StatusOK, p)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"config_epoch": s.engine.Health(true).ConfigEpoch,
		"note":         "use ?id=<policy-id> for individual policy lookup via admin API or gRPC GetPolicy for typed access",
	})
}

func (s *Server) hotkeysHandler(w http.ResponseWriter, r *http.Request) {
	limit := 10
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	writeJSON(w, http.StatusOK, s.hotkeys.Top(limit))
}

func (s *Server) configDump(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.cfg)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
