package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"infra/internal/config"
	"infra/internal/db"
	"infra/internal/email"
	"infra/internal/handlers"
	"infra/internal/logger"
	"infra/internal/queue"
	"infra/internal/repository"
	"infra/internal/router"
	"infra/internal/service"
)

func main() {
	cfg := config.Load()
	log := logger.New(logger.ParseLevel(cfg.LogLevel))

	ctx := context.Background()

	// Database
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("database connection failed", map[string]any{"error": err.Error()})
		os.Exit(1)
	}
	defer pool.Close()

	// Run migrations
	if err := runMigrations(ctx, pool); err != nil {
		log.Error("migrations failed", map[string]any{"error": err.Error()})
		os.Exit(1)
	}

	// RabbitMQ publisher
	var eventPub queue.EventPublisher
	var rabbitConn *queue.RabbitMQPublisher
	if pub, err := queue.NewRabbitMQPublisher(cfg.RabbitMQURL); err != nil {
		log.Warn("rabbitmq unavailable, using noop publisher", map[string]any{"error": err.Error()})
		eventPub = queue.NewNoopPublisher()
	} else {
		rabbitConn = pub
		eventPub = pub
		defer pub.Close()
	}

	// Kafka event logger (for analytics - events persist for future analysis)
	var eventLogger queue.EventLogger
	if len(cfg.KafkaBrokers) > 0 {
		k := queue.NewKafkaEventLogger(cfg.KafkaBrokers)
		defer k.Close()
		eventLogger = k
	} else {
		eventLogger = &queue.NoopEventLogger{}
	}

	// RabbitMQ email worker (consumes order.created, payment.failed)
	if rabbitConn != nil {
		emailer := email.NewLogSender(log)
		worker, err := queue.NewEmailWorker(cfg.RabbitMQURL, emailer, log)
		if err != nil {
			log.Warn("email worker unavailable", map[string]any{"error": err.Error()})
		} else {
			defer worker.Close()
			worker.Run(ctx)
			log.Info("email worker started", map[string]any{"queues": []string{"order.created", "payment.failed"}})
		}
	}

	orderRepo := repository.NewPostgresOrderRepo(pool)
	orderSvc := service.NewOrderService(orderRepo, eventPub, eventLogger)

	h := router.Handlers{
		Health:  handlers.Health,
		Hello:   handlers.Hello,
		Order:   handlers.NewOrderHandler(orderSvc),
		Webhook: handlers.NewWebhookHandler(orderSvc),
	}

	addr := fmt.Sprintf(":%d", cfg.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: router.New(h),
	}

	go func() {
		log.Info("server listening", map[string]any{"addr": addr, "env": cfg.Env})
		log.Info("endpoints", map[string]any{
			"health":  "GET /health",
			"create":  "POST /api/v1/orders",
			"get":     "GET /api/v1/orders/:id",
			"status":  "GET /api/v1/orders/:id/status",
			"webhook": "POST /api/v1/webhooks/payment",
		})
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server failed", map[string]any{"error": err.Error()})
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown failed", map[string]any{"error": err.Error()})
		os.Exit(1)
	}
	log.Info("server stopped")
}

func runMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	sql, err := os.ReadFile("migrations/001_init.sql")
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, string(sql))
	return err
}
