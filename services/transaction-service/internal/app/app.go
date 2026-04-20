package app

import (
"context"
"fmt"
"time"

"go.uber.org/zap"

"economy-simulator/transaction-service/config"
"economy-simulator/transaction-service/internal/handler"
"economy-simulator/transaction-service/internal/repository"
"economy-simulator/transaction-service/internal/server"
"economy-simulator/transaction-service/internal/service"

sharedpg "economy-simulator/shared/pkg/postgres"
sharedrabbitmq "economy-simulator/shared/pkg/rabbitmq"
sharedredis "economy-simulator/shared/pkg/redis"
)

type App struct {
cfg    *config.Config
log    *zap.Logger
server *server.Server
}

func New(cfg *config.Config, log *zap.Logger) (*App, error) {
ctx := context.Background()

// 1. Init DB
db, err := sharedpg.Connect(sharedpg.Config{
Host:     cfg.DBHost,
Port:     cfg.DBPort,
User:     cfg.DBUser,
Password: cfg.DBPassword,
DBName:   cfg.DBName,
SSLMode:  cfg.DBSSLMode,
})
if err != nil {
return nil, fmt.Errorf("postgres: %w", err)
}

// 2. Init Redis
rdb, err := sharedredis.Connect(ctx, sharedredis.Config{
Host:     cfg.RedisHost,
Port:     cfg.RedisPort,
Password: cfg.RedisPassword,
})
if err != nil {
return nil, fmt.Errorf("redis: %w", err)
}

// 3. Init RabbitMQ
rabbitConn, rabbitCh, err := sharedrabbitmq.Connect(cfg.RabbitMQURL)
if err != nil {
return nil, fmt.Errorf("rabbitmq: %w", err)
}
_ = rabbitCh

// 4. Dependency Injection
repo := repository.New(db, rdb, rabbitConn)
svc := service.New(repo, log)
_ = handler.NewHealthHandler // Just ensuring it's imported properly

srv := server.New(cfg.ServiceName, cfg.HTTPPort, svc, log)

return &App{cfg: cfg, log: log, server: srv}, nil
}

func (a *App) Run() error {
a.log.Info("starting HTTP server", zap.String("port", a.cfg.HTTPPort))
return a.server.Start()
}

func (a *App) Shutdown() {
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
_ = a.server.Shutdown(ctx)
}
