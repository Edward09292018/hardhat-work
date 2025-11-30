package module

import "time"

// PoolStats 连接池统计信息类型定义
// 注意：这是类型定义，实际使用在 database 包中
type PoolStats struct {
	OpenConnections   int           `json:"open_connections"`    // 当前打开的连接数
	InUse             int           `json:"in_use"`              // 正在使用的连接数
	Idle              int           `json:"idle"`                // 空闲连接数
	WaitCount         int64         `json:"wait_count"`          // 等待连接的请求数
	WaitDuration      time.Duration `json:"wait_duration"`      // 等待连接的总时间
	MaxIdleClosed     int64         `json:"max_idle_closed"`     // 因超过最大空闲时间而关闭的连接数
	MaxLifetimeClosed int64         `json:"max_lifetime_closed"` // 因超过最大生存时间而关闭的连接数
	LastUpdated       time.Time     `json:"last_updated"`       // 最后更新时间
}

