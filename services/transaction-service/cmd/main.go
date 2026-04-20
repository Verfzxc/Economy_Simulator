package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"economy-simulator/transaction-service/config"
	"economy-simulator/transaction-service/internal/app"
	sharedlog "economy-simulator/shared/pkg/logger"
)

func main() {
	cfg := config.Load()

	logger := sharedlog.MustNew(cfg.ServiceName)
	defer logger.Sync() //nolint:errcheck

	application, err := app.New(cfg, logger)
	if err != nil {
		log.Fatalf("failed to initialise app: %v", err)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := application.Run(); err != nil {
			log.Printf("server stopped: %v", err)
		}
	}()

	<-quit
	application.Shutdown()
}
