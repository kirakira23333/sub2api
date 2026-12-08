package admin

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type DatabaseCleanupHandler struct {
	service *service.DatabaseCleanupService
}

func NewDatabaseCleanupHandler(svc *service.DatabaseCleanupService) *DatabaseCleanupHandler {
	return &DatabaseCleanupHandler{service: svc}
}

func (h *DatabaseCleanupHandler) Usage(c *gin.Context) {
	info, err := h.service.Usage(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, info)
}

func (h *DatabaseCleanupHandler) Clean(c *gin.Context) {
	var req struct {
		Tables []string `json:"tables" binding:"required,min=1"`
		Mode   string   `json:"mode" binding:"required,oneof=all seven_days"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid cleanup request")
		return
	}
	deleted, err := h.service.Clean(c.Request.Context(), req.Tables, req.Mode)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": deleted})
}
