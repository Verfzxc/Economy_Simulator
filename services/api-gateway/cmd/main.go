package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"economy-simulator/api-gateway/config"
	"economy-simulator/api-gateway/internal/server"
	sharedlog "economy-simulator/shared/pkg/logger"
)

func main() {
	cfg := config.Load()

	logger := sharedlog.MustNew(cfg.ServiceName)
	defer logger.Sync() //nolint:errcheck

	srv := server.New(cfg, logger)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := srv.Start(); err != nil {
			log.Printf("server stopped: %v", err)
		}
	}()

	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
