package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"

	"erc20-backend/module"
	"erc20-backend/utils"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	configPath := flag.String("config", "config.json", "配置文件路径")
	flag.Parse()

	// 加载配置
	cfg, err := utils.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 初始化数据库
	if err := initDatabase(cfg.MySQL); err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}

	fmt.Println("数据库初始化成功！")
}

// initDatabase 初始化数据库和表结构
func initDatabase(cfg module.MySQLConfig) error {
	// 先连接到 MySQL 服务器（不指定数据库）
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/?charset=%s&parseTime=True&loc=Local",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Charset,
	)

	tempDB, err := sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("连接 MySQL 服务器失败: %v", err)
	}
	defer tempDB.Close()

	// 创建数据库
	createDBQuery := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", cfg.Database)
	if _, err := tempDB.Exec(createDBQuery); err != nil {
		return fmt.Errorf("创建数据库失败: %v", err)
	}
	fmt.Printf("数据库 %s 创建成功（如果不存在）\n", cfg.Database)

	// 连接到目标数据库
	dbDSN := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
		cfg.Charset,
	)

	db, err := sql.Open("mysql", dbDSN)
	if err != nil {
		return fmt.Errorf("连接数据库失败: %v", err)
	}
	defer db.Close()

	// 测试连接
	if err := db.Ping(); err != nil {
		return fmt.Errorf("测试数据库连接失败: %v", err)
	}

	// 创建表
	if err := createTables(db); err != nil {
		return fmt.Errorf("创建表失败: %v", err)
	}

	fmt.Println("所有表创建成功！")
	return nil
}

// createTables 创建所有表
func createTables(db *sql.DB) error {
	tables := []string{
		createBalanceTable(),
		createPointsTable(),
		createBalanceHistoryTable(),
		createPointsHistoryTable(),
	}

	for _, tableSQL := range tables {
		if _, err := db.Exec(tableSQL); err != nil {
			return err
		}
	}

	return nil
}

// createBalanceTable 创建用户总余额表
func createBalanceTable() string {
	return `
	CREATE TABLE IF NOT EXISTS user_balances (
		address VARCHAR(42) PRIMARY KEY COMMENT '用户地址',
		balance VARCHAR(78) NOT NULL COMMENT '余额（字符串格式，支持大数）',
		updated_at DATETIME NOT NULL COMMENT '更新时间',
		INDEX idx_updated_at (updated_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户总余额表';`
}

// createPointsTable 创建用户总积分表
func createPointsTable() string {
	return `
	CREATE TABLE IF NOT EXISTS user_points (
		address VARCHAR(42) PRIMARY KEY COMMENT '用户地址',
		total_points VARCHAR(78) NOT NULL COMMENT '总积分',
		last_calculated_at DATETIME NOT NULL COMMENT '上次计算时间',
		updated_at DATETIME NOT NULL COMMENT '更新时间',
		INDEX idx_last_calculated_at (last_calculated_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户总积分表';`
}

// createBalanceHistoryTable 创建用户余额变动记录表
func createBalanceHistoryTable() string {
	return `
	CREATE TABLE IF NOT EXISTS balance_history (
		id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '自增ID',
		address VARCHAR(42) NOT NULL COMMENT '用户地址',
		block_number BIGINT UNSIGNED NOT NULL COMMENT '区块号',
		transaction_hash VARCHAR(66) NOT NULL COMMENT '交易哈希',
		from_address VARCHAR(42) NOT NULL COMMENT '发送方地址',
		to_address VARCHAR(42) NOT NULL COMMENT '接收方地址',
		amount VARCHAR(78) NOT NULL COMMENT '转账金额',
		operation_type VARCHAR(20) NOT NULL DEFAULT 'transfer' COMMENT '操作类型: mint/burn/transfer',
		balance_before VARCHAR(78) NOT NULL COMMENT '变动前余额',
		balance_after VARCHAR(78) NOT NULL COMMENT '变动后余额',
		created_at DATETIME NOT NULL COMMENT '创建时间',
		INDEX idx_address (address),
		INDEX idx_block_number (block_number),
		INDEX idx_transaction_hash (transaction_hash),
		INDEX idx_created_at (created_at),
		INDEX idx_address_created_at (address, created_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户余额变动记录表';`
}

// createPointsHistoryTable 创建积分计算记录表
func createPointsHistoryTable() string {
	return `
	CREATE TABLE IF NOT EXISTS points_history (
		id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '自增ID',
		address VARCHAR(42) NOT NULL COMMENT '用户地址',
		balance VARCHAR(78) NOT NULL COMMENT '计算时的余额',
		points_earned VARCHAR(78) NOT NULL COMMENT '本次获得的积分',
		calculated_at DATETIME NOT NULL COMMENT '计算时间',
		INDEX idx_address (address),
		INDEX idx_calculated_at (calculated_at),
		INDEX idx_address_calculated_at (address, calculated_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='积分计算记录表';`
}
