package server

import (
	"context"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"economy-simulator/api-gateway/config"
)

// Server is the API gateway HTTP server.
type Server struct {
	httpServer *http.Server
	log        *zap.Logger
}

// New creates and configures the gateway server.
func New(cfg *config.Config, log *zap.Logger) *Server {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	// Gateway health
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": cfg.ServiceName})
	})

	// Reverse proxy routes
	registerProxy(r, "/auth", cfg.AuthServiceURL, log)
	registerProxy(r, "/companies", cfg.CompanyServiceURL, log)
	registerProxy(r, "/inventory", cfg.InventoryServiceURL, log)
	registerProxy(r, "/products", cfg.ProductServiceURL, log)
	registerProxy(r, "/factories", cfg.FactoryServiceURL, log)
	registerProxy(r, "/market", cfg.MarketServiceURL, log)
	registerProxy(r, "/matching", cfg.MatchingEngineURL, log)
	registerProxy(r, "/transactions", cfg.TransactionServiceURL, log)
	registerProxy(r, "/simulation", cfg.SimulationServiceURL, log)
	registerProxy(r, "/bots", cfg.BotServiceURL, log)
	registerProxy(r, "/economy", cfg.EconomyServiceURL, log)
	registerProxy(r, "/analytics", cfg.AnalyticsServiceURL, log)

	return &Server{
		httpServer: &http.Server{
			Addr:         ":" + cfg.HTTPPort,
			Handler:      r,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
		},
		log: log,
	}
}

// registerProxy wires prefix to an upstream target.
func registerProxy(r *gin.Engine, prefix, targetURL string, log *zap.Logger) {
	target, err := url.Parse(targetURL)
	if err != nil {
		log.Fatal("invalid upstream URL", zap.String("url", targetURL), zap.Error(err))
	}

	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ErrorHandler = func(w http.ResponseWriter, req *http.Request, e error) {
		log.Error("proxy error", zap.String("upstream", targetURL), zap.Error(e))
		w.WriteHeader(http.StatusBadGateway)
	}

	r.Any(prefix+"/*path", func(c *gin.Context) {
		c.Request.URL.Path = c.Param("path")
		proxy.ServeHTTP(c.Writer, c.Request)
	})
}

// Start begins listening (blocking).
func (s *Server) Start() error {
	s.log.Info("api-gateway listening", zap.String("addr", s.httpServer.Addr))
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}
