package controller

import (
	"context"

	"erc20-backend/service"
)

// TrackerController 事件追踪控制器
type TrackerController struct {
	trackerService *service.TrackerService
}

// NewTrackerController 创建事件追踪控制器
func NewTrackerController(trackerService *service.TrackerService) *TrackerController {
	return &TrackerController{
		trackerService: trackerService,
	}
}

// RebuildBalancesFromHistory 从历史区块重建余额
func (c *TrackerController) RebuildBalancesFromHistory(ctx context.Context, fromBlock uint64) error {
	return c.trackerService.RebuildBalancesFromHistory(ctx, fromBlock)
}

// WatchNewEvents 监听新事件
func (c *TrackerController) WatchNewEvents(ctx context.Context) error {
	return c.trackerService.WatchNewEvents(ctx)
}

