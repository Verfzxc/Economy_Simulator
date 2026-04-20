$ErrorActionPreference = "Stop"

$services = @(
    @{ Name="auth-service"; Port="8081"; DB="auth_db" },
    @{ Name="company-service"; Port="8082"; DB="company_db" },
    @{ Name="inventory-service"; Port="8083"; DB="inventory_db" },
    @{ Name="product-service"; Port="8084"; DB="product_db" },
    @{ Name="factory-service"; Port="8085"; DB="factory_db" },
    @{ Name="market-service"; Port="8086"; DB="market_db" },
    @{ Name="matching-engine"; Port="8087"; DB="matching_db" },
    @{ Name="transaction-service"; Port="8088"; DB="transaction_db" },
    @{ Name="simulation-service"; Port="8089"; DB="simulation_db" },
    @{ Name="bot-service"; Port="8090"; DB="bot_db" },
    @{ Name="economy-service"; Port="8091"; DB="economy_db" },
    @{ Name="analytics-service"; Port="8092"; DB="analytics_db" }
)

$baseDir = "Economy_Simulator\services"

foreach ($svc in $services) {
    $name = $svc.Name
    $port = $svc.Port
    $db = $svc.DB
    $svcDir = Join-Path $baseDir $name

    # Create directories
    $dirs = @(
        "$svcDir\cmd",
        "$svcDir\config",
        "$svcDir\internal\app",
        "$svcDir\internal\handler",
        "$svcDir\internal\server"
    )
    foreach ($d in $dirs) {
        if (-not (Test-Path $d)) {
            New-Item -ItemType Directory -Path $d | Out-Null
        }
    }

    # go.mod
    $goMod = @"
module economy-simulator/$name

go 1.22

require (
	economy-simulator/shared v0.0.0
	github.com/gin-gonic/gin v1.10.0
	go.uber.org/zap v1.27.0
)

replace economy-simulator/shared => ../../shared
"@
    Set-Content -Path "$svcDir\go.mod" -Value $goMod

    # Dockerfile
    $dockerfile = @"
# ─── Build stage ──────────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /workspace

ENV GOWORK=off

COPY shared/ ./shared/
COPY services/$name/ ./services/$name/

WORKDIR /workspace/services/$name

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /app ./cmd/...

# ─── Runtime stage ────────────────────────────────────────────────────────────
FROM alpine:3.19 AS runtime

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /app /app

EXPOSE $port

ENTRYPOINT ["/app"]
"@
    Set-Content -Path "$svcDir\Dockerfile" -Value $dockerfile

    # cmd/main.go
    $mainGo = @"
package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"economy-simulator/$name/config"
	"economy-simulator/$name/internal/app"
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
"@
    Set-Content -Path "$svcDir\cmd\main.go" -Value $mainGo

    # config/config.go
    $dbNameConst = $db
    $configGo = @"
package config

import (
	"os"
)

// Config holds all configuration values for $name.
type Config struct {
	ServiceName string
	HTTPPort    string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	RedisHost     string
	RedisPort     string
	RedisPassword string

	RabbitMQURL string
}

// Load reads config from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		ServiceName: getEnv("SERVICE_NAME", "$name"),
		HTTPPort:    getEnv("HTTP_PORT", "$port"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "economy"),
		DBPassword: getEnv("DB_PASSWORD", "economy_pass"),
		DBName:     getEnv("DB_NAME", "$dbNameConst"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		RedisHost:     getEnv("REDIS_HOST", "localhost"),
		RedisPort:     getEnv("REDIS_PORT", "6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),

		RabbitMQURL: getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
"@
    Set-Content -Path "$svcDir\config\config.go" -Value $configGo

    # internal/handler/health.go
    $healthGo = @"
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthHandler holds dependencies for health-check endpoints.
type HealthHandler struct {
	ServiceName string
}

// NewHealthHandler constructs a HealthHandler.
func NewHealthHandler(serviceName string) *HealthHandler {
	return &HealthHandler{ServiceName: serviceName}
}

// Health returns a simple status response.
//
//	GET /health
func (h *HealthHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": h.ServiceName,
	})
}
"@
    Set-Content -Path "$svcDir\internal\handler\health.go" -Value $healthGo

    # internal/server/server.go
    $serverGo = @"
package server

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"economy-simulator/$name/internal/handler"
)

// Server wraps gin.Engine with lifecycle helpers.
type Server struct {
	router      *gin.Engine
	httpServer  *http.Server
	serviceName string
}

// New creates and configures the HTTP server.
func New(serviceName, port string) *Server {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	s := &Server{
		router:      r,
		serviceName: serviceName,
		httpServer: &http.Server{
			Addr:         ":" + port,
			Handler:      r,
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
		},
	}
	s.registerRoutes()
	return s
}

func (s *Server) registerRoutes() {
	health := handler.NewHealthHandler(s.serviceName)
	s.router.GET("/health", health.Health)
}

// Start begins listening (blocking).
func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}
"@
    Set-Content -Path "$svcDir\internal\server\server.go" -Value $serverGo

    # internal/app/app.go
    $appGo = @"
package app

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"economy-simulator/$name/config"
	"economy-simulator/$name/internal/server"
	sharedpg "economy-simulator/shared/pkg/postgres"
	sharedredis "economy-simulator/shared/pkg/redis"
	sharedrabbitmq "economy-simulator/shared/pkg/rabbitmq"
)

// App composes all dependencies of $name.
type App struct {
	cfg    *config.Config
	log    *zap.Logger
	server *server.Server
}

// New wires all dependencies together.
func New(cfg *config.Config, log *zap.Logger) (*App, error) {
	ctx := context.Background()

	// ── PostgreSQL ──────────────────────────────────────────────────────────
	_, err := sharedpg.Connect(sharedpg.Config{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
		DBName:   cfg.DBName,
		SSLMode:  cfg.DBSSLMode,
	})
	if err != nil {
		return nil, fmt.Errorf("app: postgres: %w", err)
	}
	log.Info("connected to PostgreSQL", zap.String("db", cfg.DBName))

	// ── Redis ───────────────────────────────────────────────────────────────
	_, err = sharedredis.Connect(ctx, sharedredis.Config{
		Host:     cfg.RedisHost,
		Port:     cfg.RedisPort,
		Password: cfg.RedisPassword,
	})
	if err != nil {
		return nil, fmt.Errorf("app: redis: %w", err)
	}
	log.Info("connected to Redis")

	// ── RabbitMQ ────────────────────────────────────────────────────────────
	conn, ch, err := sharedrabbitmq.Connect(cfg.RabbitMQURL)
	if err != nil {
		return nil, fmt.Errorf("app: rabbitmq: %w", err)
	}
	_ = conn
	if _, err = sharedrabbitmq.DeclareQueue(ch, "events"); err != nil {
		return nil, fmt.Errorf("app: declare queue: %w", err)
	}
	log.Info("connected to RabbitMQ, queue 'events' declared")

	srv := server.New(cfg.ServiceName, cfg.HTTPPort)
	return &App{cfg: cfg, log: log, server: srv}, nil
}

// Run starts the HTTP server. Blocking call.
func (a *App) Run() error {
	a.log.Info("starting HTTP server",
		zap.String("service", a.cfg.ServiceName),
		zap.String("port", a.cfg.HTTPPort),
	)
	return a.server.Start()
}

// Shutdown gracefully stops the app.
func (a *App) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = a.server.Shutdown(ctx)
}
"@
    Set-Content -Path "$svcDir\internal\app\app.go" -Value $appGo

}

Write-Host "SCAFFOLDING_COMPLETE"
