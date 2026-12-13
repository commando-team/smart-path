package router

import (
	"github.com/commando-team/smart-path/internal/domain"
	"github.com/google/uuid"
)

type RoutingStrategy string

const (
	StrategySmart RoutingStrategy = "smart"
	StrategyCheap RoutingStrategy = "cheap"
)

const (
	WeightFee     = 100
	WeightLatency = 1
	WeightFailure = 200
)

var DefaultChannels = []*domain.Channel{
	{
		Id:             uuid.New(),
		Name:           "T-Bank",
		IsActive:       true,
		FeePercent:     0,
		SuccessPercent: 99,
		LatencyMs:      100,
	},
	{
		Id:             uuid.New(),
		Name:           "Sberbank",
		IsActive:       true,
		FeePercent:     10,
		SuccessPercent: 80,
		LatencyMs:      500,
	},
}

func GetBestChannel(channels []*domain.Channel) *domain.Channel {
	return GetBestChannelByStrategy(channels, StrategySmart)
}

func GetBestChannelByStrategy(channels []*domain.Channel, strategy RoutingStrategy) *domain.Channel {
	return SelectChannel(channels, strategy, nil).Selected
}

func calculateScore(channel *domain.Channel) int64 {
	failurePercent := 100 - channel.SuccessPercent

	return (channel.FeePercent * WeightFee) +
		(channel.LatencyMs * WeightLatency) +
		(failurePercent * WeightFailure)
}
