package handler

import (
"net/http"

"github.com/gin-gonic/gin"
"economy-simulator/transaction-service/internal/service"
)

type HealthHandler struct {
serviceName string
svc         *service.Service
}

func NewHealthHandler(serviceName string, svc *service.Service) *HealthHandler {
return &HealthHandler{
serviceName: serviceName,
svc:         svc,
}
}

func (h *HealthHandler) Health(c *gin.Context) {
status := h.svc.CheckHealth(c.Request.Context())
c.JSON(http.StatusOK, gin.H{
"status":   "ok",
"service":  h.serviceName,
"db":       status.DB,
"redis":    status.Redis,
"rabbitmq": status.RabbitMQ,
})
}
