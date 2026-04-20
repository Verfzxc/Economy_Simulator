package service

import (
"context"

"go.uber.org/zap"
"economy-simulator/transaction-service/internal/repository"
)

type Service struct {
repo *repository.Repository
log  *zap.Logger
}

func New(repo *repository.Repository, log *zap.Logger) *Service {
return &Service{
repo: repo,
log:  log,
}
}

type HealthStatus struct {
DB       string `json:"db"`
Redis    string `json:"redis"`
RabbitMQ string `json:"rabbitmq"`
}

func (s *Service) CheckHealth(ctx context.Context) HealthStatus {
status := HealthStatus{
DB:       "ok",
Redis:    "ok",
RabbitMQ: "ok",
}

if err := s.repo.PingDB(ctx); err != nil {
status.DB = "error"
s.log.Warn("db health check failed", zap.Error(err))
}
if err := s.repo.PingRedis(ctx); err != nil {
status.Redis = "error"
s.log.Warn("redis health check failed", zap.Error(err))
}
if err := s.repo.PingRabbit(); err != nil {
status.RabbitMQ = "error"
s.log.Warn("rabbitmq health check failed", zap.Error(err))
}

return status
}
