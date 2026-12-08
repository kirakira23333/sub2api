package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type DailyCheckinHandler struct {
	service *service.DailyCheckinService
}

func NewDailyCheckinHandler(svc *service.DailyCheckinService) *DailyCheckinHandler {
	return &DailyCheckinHandler{service: svc}
}

func (h *DailyCheckinHandler) Status(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	status, err := h.service.Status(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, status)
}

func (h *DailyCheckinHandler) Claim(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	status, err := h.service.Claim(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, status)
}

func (h *DailyCheckinHandler) Config(c *gin.Context) {
	cfg, err := h.service.Config(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

func (h *DailyCheckinHandler) SaveConfig(c *gin.Context) {
	var cfg service.DailyCheckinRules
	if err := c.ShouldBindJSON(&cfg); err != nil {
		response.BadRequest(c, "Invalid check-in settings")
		return
	}
	if err := h.service.SaveConfig(c.Request.Context(), cfg); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	h.Config(c)
}
