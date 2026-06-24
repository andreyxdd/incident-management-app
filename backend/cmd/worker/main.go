package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/hibiken/asynq"

	"live-coding/internal/config"
	"live-coding/internal/platform"
	"live-coding/internal/worker"
)

func main() {
	cfg := config.Load()
	log := platform.NewLogger()

	srv := asynq.NewServer(
		asynq.RedisClientOpt{Addr: cfg.RedisAddr},
		asynq.Config{Concurrency: 2},
	)
	rdb, err := platform.NewRedis(cfg.RedisAddr)
	if err != nil {
		log.Error("redis", "err", err)
		os.Exit(1)
	}
	defer rdb.Close()
	proc := &worker.Processor{Log: log, RDB: rdb}
	mux := worker.NewMux(proc)

	go func() {
		log.Info("worker starting", "redis", cfg.RedisAddr)
		if err := srv.Run(mux); err != nil {
			log.Error("worker", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	srv.Shutdown()
	log.Info("worker stopped")
}
