package main

import (
	"context"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	gossipguardv1 "github.com/adity/gossip-guard/api/gen/gossipguard/v1"
	"github.com/adity/gossip-guard/internal/adminapi"
	"github.com/adity/gossip-guard/internal/cache"
	"github.com/adity/gossip-guard/internal/config"
	"github.com/adity/gossip-guard/internal/gossip"
	"github.com/adity/gossip-guard/internal/limiter"
	"github.com/adity/gossip-guard/internal/metrics"
	"github.com/adity/gossip-guard/internal/middleware"
	"github.com/adity/gossip-guard/internal/policy"
	"github.com/adity/gossip-guard/internal/redisstore"
	"github.com/adity/gossip-guard/internal/service"
	"github.com/adity/gossip-guard/internal/tracing"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

func main() {
	var configPath string
	flag.StringVar(&configPath, "config", "configs/dev.yaml", "Path to the YAML configuration file")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load(configPath)
	if err != nil {
		logger.Error("load_config", "error", err)
		os.Exit(1)
	}

	matcher, err := policy.NewMatcher(cfg.Policies)
	if err != nil {
		logger.Error("compile_policies", "error", err)
		os.Exit(1)
	}
	policyCache := cache.NewPolicyCache(matcher)

	redisClient := redis.NewClient(&redis.Options{
		Addr:         cfg.Redis.Address,
		Username:     cfg.Redis.Username,
		Password:     cfg.Redis.Password,
		DB:           cfg.Redis.DB,
		MaxRetries:   cfg.Redis.MaxRetries,
		PoolSize:     cfg.Redis.PoolSize,
		MinIdleConns: cfg.Redis.MinIdleConns,
		DialTimeout:  cfg.Redis.DialTimeout,
		ReadTimeout:  cfg.Redis.ReadTimeout,
		WriteTimeout: cfg.Redis.WriteTimeout,
	})
	defer redisClient.Close()

	store, err := redisstore.New(redisClient, cfg.Redis.KeyPrefix)
	if err != nil {
		logger.Error("create_redis_store", "error", err)
		os.Exit(1)
	}

	startCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := store.Warm(startCtx); err != nil {
		logger.Warn("warm_scripts_failed", "error", err)
	}

	cluster, err := gossip.NewCluster(cfg, configEpoch(matcher.All()))
	if err != nil {
		logger.Error("create_cluster", "error", err)
		os.Exit(1)
	}
	defer cluster.Shutdown()

	reg := prometheus.NewRegistry()
	collector := metrics.New(reg)
	hotkeys := cache.NewHotKeyTracker()
	engine := limiter.NewEngine(cfg, store, policyCache, cluster, nil)
	svc := service.New(engine, collector, hotkeys, store)

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			middleware.AuthUnaryInterceptor(""),
			middleware.LoggingUnaryInterceptor(logger),
			tracing.UnaryInterceptor(),
		),
	)
	gossipguardv1.RegisterGossipGuardServer(grpcServer, svc)

	grpcListener, err := net.Listen("tcp", cfg.Server.GRPCListenAddress)
	if err != nil {
		logger.Error("listen_grpc", "error", err)
		os.Exit(1)
	}

	adminServer := &http.Server{
		Addr:              cfg.Server.AdminListenAddress,
		Handler:           adminapi.New(cfg, engine, collector, store, hotkeys).Handler(),
		ReadHeaderTimeout: 2 * time.Second,
	}

	go func() {
		logger.Info("grpc_listen", "addr", cfg.Server.GRPCListenAddress)
		if err := grpcServer.Serve(grpcListener); err != nil {
			logger.Error("serve_grpc", "error", err)
		}
	}()

	go func() {
		logger.Info("admin_listen", "addr", cfg.Server.AdminListenAddress)
		if err := adminServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("serve_admin", "error", err)
		}
	}()

	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			collector.PeerCount.Set(float64(len(cluster.List())))
			collector.ConfigEpoch.Set(float64(configEpoch(matcher.All())))
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	logger.Info("shutdown_start")
	cluster.SetDraining(true)
	grpcServer.GracefulStop()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	_ = adminServer.Shutdown(shutdownCtx)
	logger.Info("shutdown_complete")
}

func configEpoch(policies []policy.Policy) uint64 {
	var epoch uint64
	for _, p := range policies {
		if p.Version > epoch {
			epoch = p.Version
		}
	}
	return epoch
}
