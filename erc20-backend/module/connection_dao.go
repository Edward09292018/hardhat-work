package module

import (
	"database/sql"
	"sync"
)

// Connection 数据库连接类型定义
// 注意：这是类型定义，实际实现应该在 database 包中
type Connection struct {
	DB     *sql.DB
	Config MySQLConfig
	Mu     sync.RWMutex
	Stats  *PoolStats
}
