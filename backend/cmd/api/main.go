package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hibiken/asynq"

	"live-coding/internal/config"
	"live-coding/internal/contract"
	"live-coding/internal/demo"
	"live-coding/internal/incidents"
	httpx "live-coding/internal/http"
	"live-coding/internal/platform"
	"live-coding/internal/sse"
	"live-coding/internal/ws"
)

func main() {
	cfg := config.Load()
	log := platform.NewLogger()

	db, err := platform.NewPostgres(cfg.PostgresDSN)
	if err != nil {
		log.Error("postgres", "err", err)
		os.Exit(1)
	}
	if err := demo.MigrateItems(db); err != nil {
		log.Error("migrate items", "err", err)
		os.Exit(1)
	}
	if err := incidents.Migrate(db); err != nil {
		log.Error("migrate incidents", "err", err)
		os.Exit(1)
	}

	var mongoClient = platform.MustMongo(cfg, log)
	redisClient, err := platform.NewRedis(cfg.RedisAddr)
	if err != nil {
		log.Error("redis", "err", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	asynqClient := asynq.NewClient(asynq.RedisClientOpt{Addr: cfg.RedisAddr})
	defer asynqClient.Close()

	doc, err := httpx.LoadOpenAPIDoc(contract.OpenAPIYAML)
	if err != nil {
		log.Error("openapi", "err", err)
		os.Exit(1)
	}

	hub := ws.NewHub()
	hub.SubscribeRedis(redisClient)
	broker := sse.NewBroker()

	r, err := httpx.NewRouter(httpx.Deps{
		Log:            log,
		DB:             db,
		Mongo:          mongoClient,
		MongoEnabled:   cfg.MongoEnabled,
		AsynqClient:    asynqClient,
		Hub:            hub,
		SSE:            broker,
		SwaggerEnabled: cfg.SwaggerEnabled,
		OpenAPIDoc:     doc,
	})
	if err != nil {
		log.Error("router", "err", err)
		os.Exit(1)
	}

	srv := &http.Server{Addr: cfg.Addr, Handler: r}
	go func() {
		log.Info("api listening", "addr", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("listen", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	log.Info("shutdown complete")
}
