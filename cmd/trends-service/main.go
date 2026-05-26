package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"test-trends/internal/abuse"
	"test-trends/internal/aggregator"
	"test-trends/internal/config"
	"test-trends/internal/consumer"
	"test-trends/internal/dbmigrate"
	"test-trends/internal/httpapi"
	"test-trends/internal/ingest"
	"test-trends/internal/metrics"
	"test-trends/internal/stoplist"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil && !errors.Is(err, context.Canceled) {
		logger.Error("service stopped", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ctx, cancel := context.WithCancelCause(rootCtx)
	defer cancel(nil)

	db, err := sql.Open("pgx", cfg.PostgresDSN)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		return err
	}

	if err := dbmigrate.Up(ctx, db, cfg.MigrationsDir); err != nil {
		return err
	}

	stopRepo := stoplist.NewRepository(db)
	stopCache := stoplist.NewCache()
	stopService := stoplist.NewService(stopRepo, stopCache)
	if err := stopService.Load(ctx); err != nil {
		return err
	}

	agg, err := aggregator.New(time.Duration(cfg.WindowSeconds)*time.Second, time.Duration(cfg.BucketSeconds)*time.Second)
	if err != nil {
		return err
	}

	m := metrics.New()
	limiter := abuse.NewLimiter(abuse.Config{
		SessionLimit: cfg.AntiAbuseSessionLimit,
		UserLimit:    cfg.AntiAbuseUserLimit,
		IPLimit:      cfg.AntiAbuseIPLimit,
		Window:       cfg.AntiAbuseWindow,
	})

	processor := ingest.NewProcessor(agg, stopService, limiter, m)
	rabbit := consumer.New(consumer.Config{
		URL:        cfg.RabbitMQURL,
		Exchange:   cfg.RabbitMQExchange,
		Queue:      cfg.RabbitMQQueue,
		RoutingKey: cfg.RabbitMQRoutingKey,
		DLX:        cfg.RabbitMQDLX,
		DLQ:        cfg.RabbitMQDLQ,
	}, processor, m, logger)

	handler := httpapi.NewHandler(agg, stopService, cfg.MaxTop, m)
	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpapi.NewRouter(handler),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 3)
	var wg sync.WaitGroup

	wg.Go(func() {
		logger.Info("http server starting", slog.String("addr", cfg.HTTPAddr))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	})

	wg.Go(func() {
		if err := rabbit.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			errCh <- err
		}
	})

	wg.Go(func() {
		runSnapshotLoop(ctx, agg, stopService, m, cfg.SnapshotInterval, cfg.MaxTop)
	})

	select {
	case <-rootCtx.Done():
		cancel(rootCtx.Err())
	case err := <-errCh:
		cancel(err)
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Warn("http shutdown failed", slog.String("error", err.Error()))
	}

	wg.Wait()
	return context.Cause(ctx)
}

func runSnapshotLoop(ctx context.Context, agg *aggregator.Aggregator, stopWords *stoplist.Service, m *metrics.Metrics, interval time.Duration, maxTop int) {
	rebuild := func(now time.Time) {
		start := time.Now()
		agg.RebuildTopSnapshot(now, maxTop, stopWords.Allow)
		m.ObserveSnapshotDuration(time.Since(start))
		m.SetUniqueQueries(agg.UniqueQueries())
	}

	rebuild(time.Now().UTC())

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			rebuild(now.UTC())
		}
	}
}
