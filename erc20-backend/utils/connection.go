package utils

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"erc20-backend/module"

	_ "github.com/go-sql-driver/mysql"
)

// NewConnection 创建数据库连接
func NewConnection(cfg module.MySQLConfig) (*module.Connection, error) {
	dsn := buildDSN(cfg)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %v", err)
	}

	configurePool(db, cfg)

	if err := testConnection(db); err != nil {
		db.Close()
		return nil, err
	}

	conn := &module.Connection{
		DB:     db,
		Config: cfg,
		Stats:  &module.PoolStats{LastUpdated: time.Now()},
	}

	go monitorPool(conn)

	log.Printf("数据库连接池初始化成功: MaxOpen=%d, MaxIdle=%d, MaxLifetime=%ds, MaxIdleTime=%ds",
		cfg.MaxOpenConns,
		cfg.MaxIdleConns,
		cfg.ConnMaxLifetime,
		cfg.ConnMaxIdleTime,
	)

	return conn, nil
}

// buildDSN 构建数据库连接字符串
func buildDSN(cfg module.MySQLConfig) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local&timeout=%ds&readTimeout=%ds&writeTimeout=%ds",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
		cfg.Charset,
		cfg.Timeout,
		cfg.ReadTimeout,
		cfg.WriteTimeout,
	)
}

// configurePool 配置连接池
func configurePool(db *sql.DB, cfg module.MySQLConfig) {
	if cfg.MaxOpenConns > 0 {
		db.SetMaxOpenConns(cfg.MaxOpenConns)
	} else {
		db.SetMaxOpenConns(100)
	}

	if cfg.MaxIdleConns > 0 {
		db.SetMaxIdleConns(cfg.MaxIdleConns)
	} else {
		db.SetMaxIdleConns(10)
	}

	if cfg.ConnMaxLifetime > 0 {
		db.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)
	} else {
		db.SetConnMaxLifetime(time.Hour)
	}

	if cfg.ConnMaxIdleTime > 0 {
		db.SetConnMaxIdleTime(time.Duration(cfg.ConnMaxIdleTime) * time.Second)
	} else {
		db.SetConnMaxIdleTime(10 * time.Minute)
	}
}

// testConnection 测试数据库连接
func testConnection(db *sql.DB) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("连接数据库失败: %v", err)
	}
	return nil
}

// monitorPool 监控连接池状态
func monitorPool(conn *module.Connection) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		stats := conn.DB.Stats()
		conn.Mu.Lock()
		conn.Stats = &module.PoolStats{
			OpenConnections:   stats.OpenConnections,
			InUse:             stats.InUse,
			Idle:              stats.Idle,
			WaitCount:         stats.WaitCount,
			WaitDuration:      stats.WaitDuration,
			MaxIdleClosed:     stats.MaxIdleClosed,
			MaxLifetimeClosed: stats.MaxLifetimeClosed,
			LastUpdated:       time.Now(),
		}
		conn.Mu.Unlock()

		if stats.WaitCount > 0 {
			log.Printf("数据库连接池警告: 等待连接数=%d, 等待时间=%v, 使用中=%d, 空闲=%d, 总连接=%d",
				stats.WaitCount,
				stats.WaitDuration,
				stats.InUse,
				stats.Idle,
				stats.OpenConnections,
			)
		}
	}
}

// GetPoolStats 获取连接池统计信息
func GetPoolStats(conn *module.Connection) *module.PoolStats {
	stats := conn.DB.Stats()
	return &module.PoolStats{
		OpenConnections:   stats.OpenConnections,
		InUse:             stats.InUse,
		Idle:              stats.Idle,
		WaitCount:         stats.WaitCount,
		WaitDuration:      stats.WaitDuration,
		MaxIdleClosed:     stats.MaxIdleClosed,
		MaxLifetimeClosed: stats.MaxLifetimeClosed,
		LastUpdated:       time.Now(),
	}
}

// PrintPoolStats 打印连接池统计信息
func PrintPoolStats(conn *module.Connection) {
	stats := GetPoolStats(conn)
	fmt.Printf("\n=== 数据库连接池状态 ===\n")
	fmt.Printf("当前打开连接数: %d\n", stats.OpenConnections)
	fmt.Printf("正在使用连接数: %d\n", stats.InUse)
	fmt.Printf("空闲连接数: %d\n", stats.Idle)
	fmt.Printf("等待连接请求数: %d\n", stats.WaitCount)
	fmt.Printf("等待连接总时间: %v\n", stats.WaitDuration)
	fmt.Printf("因超时关闭的连接数: %d (空闲) / %d (生存时间)\n", stats.MaxIdleClosed, stats.MaxLifetimeClosed)
	fmt.Printf("最后更新时间: %s\n", stats.LastUpdated.Format("2006-01-02 15:04:05"))
	fmt.Println("---")
}

// HealthCheck 健康检查
func HealthCheck(conn *module.Connection, ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return conn.DB.PingContext(ctx)
}

// ExecWithContext 带上下文的执行
func ExecWithContext(conn *module.Connection, ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	return conn.DB.ExecContext(ctx, query, args...)
}

// QueryWithContext 带上下文的查询
func QueryWithContext(conn *module.Connection, ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	return conn.DB.QueryContext(ctx, query, args...)
}

// QueryRowWithContext 带上下文的单行查询
func QueryRowWithContext(conn *module.Connection, ctx context.Context, query string, args ...interface{}) *sql.Row {
	if ctx == nil {
		ctx = context.Background()
	}
	return conn.DB.QueryRowContext(ctx, query, args...)
}
