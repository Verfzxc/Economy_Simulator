package server

import (
"context"
"net/http"
"time"

"github.com/gin-gonic/gin"
"go.uber.org/zap"

"economy-simulator/transaction-service/internal/handler"
"economy-simulator/transaction-service/internal/service"
)

type Server struct {
router      *gin.Engine
httpServer  *http.Server
serviceName string
log         *zap.Logger
}

func New(serviceName, port string, svc *service.Service, log *zap.Logger) *Server {
gin.SetMode(gin.ReleaseMode)
r := gin.New()
r.Use(gin.Recovery())

s := &Server{
router:      r,
serviceName: serviceName,
log:         log,
httpServer: &http.Server{
Addr:         ":" + port,
Handler:      r,
ReadTimeout:  10 * time.Second,
WriteTimeout: 10 * time.Second,
},
}

healthHandler := handler.NewHealthHandler(serviceName, svc)
r.GET("/health", healthHandler.Health)

return s
}

func (s *Server) Start() error {
return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
return s.httpServer.Shutdown(ctx)
}
