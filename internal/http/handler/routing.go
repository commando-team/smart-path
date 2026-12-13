package handler

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/commando-team/smart-path/internal/domain"
	"github.com/commando-team/smart-path/internal/logger"
	"github.com/commando-team/smart-path/internal/router"
	"github.com/gin-gonic/gin"
)

type ChannelLister interface {
	ListChannels(ctx context.Context) ([]*domain.Channel, error)
}

type RoutingHandler struct {
	log      *slog.Logger
	channels ChannelLister
}

func NewRoutingHandler(log *slog.Logger, channels ChannelLister) *RoutingHandler {
	return &RoutingHandler{
		log:      log,
		channels: channels,
	}
}

type CompareStrategiesRequest struct {
	EventsCount int   `json:"eventsCount" binding:"omitempty,gt=0,lte=10000" example:"100"`
	Amount      int64 `json:"amount" binding:"omitempty,gt=0" example:"1000"`
	Seed        int64 `json:"seed" example:"42"`
}

// CompareStrategies godoc
// @Summary      Сравнение стратегий маршрутизации
// @Description  Прогоняет одинаковый поток событий через стратегии cheap и smart на текущих каналах
// @Tags         Routing
// @Accept       json
// @Produce      json
// @Param        request body handler.CompareStrategiesRequest true "Параметры сравнения"
// @Success      200 {object} router.ComparisonReport
// @Router       /routing/compare [post]
func (h *RoutingHandler) CompareStrategies(c *gin.Context) {
	var req CompareStrategiesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	if req.EventsCount == 0 {
		req.EventsCount = 100
	}
	if req.Amount == 0 {
		req.Amount = 1000
	}
	if req.Seed == 0 {
		req.Seed = 42
	}

	channels, err := h.channels.ListChannels(c.Request.Context())
	if err != nil {
		h.log.Error("failed to list channels for strategy comparison", logger.Err(err))
		c.Status(http.StatusInternalServerError)
		return
	}

	report := router.CompareStrategies(channels, req.EventsCount, req.Amount, req.Seed, time.Now().UTC())
	c.JSON(http.StatusOK, report)
}
