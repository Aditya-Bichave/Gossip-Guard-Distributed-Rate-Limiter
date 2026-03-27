package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/adity/gossip-guard/internal/model"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Collector struct {
	reg                  prometheus.Gatherer
	ChecksTotal          *prometheus.CounterVec
	RedisEvalLatency     *prometheus.HistogramVec
	RedisEvalErrorsTotal prometheus.Counter
	PolicyCacheHits      prometheus.Counter
	PolicyCacheMisses    prometheus.Counter
	DegradedModeActive   prometheus.Gauge
	PeerCount            prometheus.Gauge
	ConfigEpoch          prometheus.Gauge
	RequestCostTotal     prometheus.Counter
}

func New(reg prometheus.Registerer) *Collector {
	gatherer, _ := reg.(prometheus.Gatherer)
	return &Collector{
		reg: gatherer,
		ChecksTotal: promauto.With(reg).NewCounterVec(prometheus.CounterOpts{
			Name: "gossip_guard_checks_total",
			Help: "Total number of rate-limit checks by outcome and policy.",
		}, []string{"outcome", "policy", "algorithm", "degraded"}),
		RedisEvalLatency: promauto.With(reg).NewHistogramVec(prometheus.HistogramOpts{
			Name:    "gossip_guard_redis_eval_latency_seconds",
			Help:    "Latency for Redis eval operations.",
			Buckets: prometheus.DefBuckets,
		}, []string{"algorithm"}),
		RedisEvalErrorsTotal: promauto.With(reg).NewCounter(prometheus.CounterOpts{
			Name: "gossip_guard_redis_eval_errors_total",
			Help: "Redis eval errors.",
		}),
		PolicyCacheHits: promauto.With(reg).NewCounter(prometheus.CounterOpts{
			Name: "gossip_guard_policy_cache_hits_total",
			Help: "Policy cache hits.",
		}),
		PolicyCacheMisses: promauto.With(reg).NewCounter(prometheus.CounterOpts{
			Name: "gossip_guard_policy_cache_misses_total",
			Help: "Policy cache misses.",
		}),
		DegradedModeActive: promauto.With(reg).NewGauge(prometheus.GaugeOpts{
			Name: "gossip_guard_degraded_mode_active",
			Help: "Whether degraded mode is currently active.",
		}),
		PeerCount: promauto.With(reg).NewGauge(prometheus.GaugeOpts{
			Name: "gossip_guard_peer_count",
			Help: "Number of peers observed via gossip.",
		}),
		ConfigEpoch: promauto.With(reg).NewGauge(prometheus.GaugeOpts{
			Name: "gossip_guard_config_epoch",
			Help: "Current config epoch.",
		}),
		RequestCostTotal: promauto.With(reg).NewCounter(prometheus.CounterOpts{
			Name: "gossip_guard_request_cost_total",
			Help: "Total request cost consumed by checks.",
		}),
	}
}

func (c *Collector) ObserveDecision(dec model.Decision) {
	outcome := "allowed"
	if !dec.Allowed {
		outcome = "denied"
	}
	c.ChecksTotal.WithLabelValues(outcome, dec.AppliedPolicy.ID, string(dec.AppliedPolicy.Algorithm), strconv.FormatBool(dec.Degraded)).Inc()
	if dec.Degraded {
		c.DegradedModeActive.Set(1)
		return
	}
	c.DegradedModeActive.Set(0)
}

func (c *Collector) ObserveRedisEval(algorithm model.Algorithm, duration time.Duration, err error) {
	c.RedisEvalLatency.WithLabelValues(string(algorithm)).Observe(duration.Seconds())
	if err != nil {
		c.RedisEvalErrorsTotal.Inc()
	}
}

func (c *Collector) Handler() http.Handler {
	if c.reg == nil {
		return promhttp.Handler()
	}
	return promhttp.HandlerFor(c.reg, promhttp.HandlerOpts{})
}
