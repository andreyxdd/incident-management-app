package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"live-coding/internal/config"
	"live-coding/internal/contract"
	"live-coding/internal/incidents"
	httpx "live-coding/internal/http"
	"live-coding/internal/platform"
)

func main() {
	cfg := config.Load()
	log := platform.NewLogger()

	db, err := platform.NewPostgres(cfg.PostgresDSN)
	if err != nil {
		log.Error("postgres", "err", err)
		os.Exit(1)
	}
	if err := incidents.Migrate(db); err != nil {
		log.Error("migrate incidents", "err", err)
		os.Exit(1)
	}

	doc, err := httpx.LoadOpenAPIDoc(contract.OpenAPIYAML)
	if err != nil {
		log.Error("openapi", "err", err)
		os.Exit(1)
	}

	r, err := httpx.NewRouter(httpx.Deps{
		Log:            log,
		DB:             db,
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
