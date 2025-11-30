package module

import "time"

// PointsService 积分计算服务类型定义
// 注意：这是类型定义，实际实现应该在 service 包中
type PointsService struct {
	Ticker *time.Ticker
	Done   chan bool
}
