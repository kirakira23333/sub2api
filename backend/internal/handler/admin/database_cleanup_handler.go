package admin

import (
	"time"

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
		Table  string    `json:"table" binding:"required"`
		Before time.Time `json:"before" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid cleanup request")
		return
	}
	deleted, err := h.service.CleanBatch(c.Request.Context(), req.Table, req.Before)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": deleted})
}
