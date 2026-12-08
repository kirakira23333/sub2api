package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type SharedPoolHandler struct {
	service *service.SharedPoolService
}

func NewSharedPoolHandler(svc *service.SharedPoolService) *SharedPoolHandler {
	return &SharedPoolHandler{service: svc}
}

func (h *SharedPoolHandler) Status(c *gin.Context) {
	groups, err := h.service.Status(c.Request.Context(), c.Query("details") == "true")
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, groups)
}

func (h *SharedPoolHandler) Config(c *gin.Context) {
	cfg, err := h.service.Config(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

func (h *SharedPoolHandler) SaveConfig(c *gin.Context) {
	var cfg service.SharedPoolConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		response.BadRequest(c, "Invalid shared pool settings")
		return
	}
	if err := h.service.SaveConfig(c.Request.Context(), cfg); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	h.Config(c)
}
