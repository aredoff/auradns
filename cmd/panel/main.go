package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/auradns/auradns/internal/api"
	"github.com/auradns/auradns/internal/db"
	"github.com/auradns/auradns/internal/rules"
	"github.com/auradns/auradns/internal/stats"
	"github.com/auradns/auradns/pkg/clickhouse"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	dbPath := env("DB_PATH", "/data/auradns.db")
	rulesDir := env("COREDNS_RULES_DIR", "/etc/coredns/rules")
	listenAddr := env("LISTEN_ADDR", ":8080")

	store, err := db.Open(dbPath)
	if err != nil {
		logger.Error("open database", "error", err)
		os.Exit(1)
	}
	defer store.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	statsRepo, err := stats.OpenClickHouse(ctx, clickhouse.ConfigFromEnv())
	cancel()
	if err != nil {
		logger.Error("open clickhouse", "error", err)
		os.Exit(1)
	}
	defer statsRepo.Close()

	generator := rules.NewGenerator(rulesDir)
	server := api.NewServer(store, statsRepo, generator, logger)

	if err := server.SyncOnStart(); err != nil {
		logger.Error("initial policy sync failed", "error", err)
		os.Exit(1)
	}

	runCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	httpServer := &http.Server{
		Addr:              listenAddr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("panel listening", "addr", listenAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-runCtx.Done()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = httpServer.Shutdown(shutdownCtx)
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
