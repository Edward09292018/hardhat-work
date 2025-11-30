package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"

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

	// 连接数据库
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.MySQL.User,
		cfg.MySQL.Password,
		cfg.MySQL.Host,
		cfg.MySQL.Port,
		cfg.MySQL.Database,
		cfg.MySQL.Charset,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}
	defer db.Close()

	// 测试连接
	if err := db.Ping(); err != nil {
		log.Fatalf("测试数据库连接失败: %v", err)
	}

	log.Println("开始数据库迁移：添加 operation_type 字段...")

	// 检查字段是否存在
	var columnExists bool
	checkQuery := `
		SELECT COUNT(*) > 0 
		FROM INFORMATION_SCHEMA.COLUMNS 
		WHERE TABLE_SCHEMA = ? 
		  AND TABLE_NAME = 'balance_history' 
		  AND COLUMN_NAME = 'operation_type'
	`
	err = db.QueryRow(checkQuery, cfg.MySQL.Database).Scan(&columnExists)
	if err != nil {
		log.Fatalf("检查字段失败: %v", err)
	}

	if columnExists {
		log.Println("字段 operation_type 已存在，跳过添加")
	} else {
		// 添加字段
		alterQuery := `
			ALTER TABLE balance_history 
			ADD COLUMN operation_type VARCHAR(20) NOT NULL DEFAULT 'transfer' 
			COMMENT '操作类型: mint/burn/transfer' 
			AFTER amount
		`
		_, err = db.Exec(alterQuery)
		if err != nil {
			log.Fatalf("添加字段失败: %v", err)
		}
		log.Println("字段 operation_type 添加成功")
	}

	// 更新现有记录的操作类型
	zeroAddress := "0x0000000000000000000000000000000000000000"

	// Mint: from_address 为零地址
	result, err := db.Exec(`
		UPDATE balance_history 
		SET operation_type = 'mint' 
		WHERE from_address = ? 
		  AND to_address != ?
	`, zeroAddress, zeroAddress)
	if err != nil {
		log.Printf("更新 mint 记录失败: %v", err)
	} else {
		rows, _ := result.RowsAffected()
		log.Printf("更新了 %d 条 mint 记录", rows)
	}

	// Burn: to_address 为零地址
	result, err = db.Exec(`
		UPDATE balance_history 
		SET operation_type = 'burn' 
		WHERE to_address = ? 
		  AND from_address != ?
	`, zeroAddress, zeroAddress)
	if err != nil {
		log.Printf("更新 burn 记录失败: %v", err)
	} else {
		rows, _ := result.RowsAffected()
		log.Printf("更新了 %d 条 burn 记录", rows)
	}

	// Transfer: from_address 和 to_address 都不是零地址
	result, err = db.Exec(`
		UPDATE balance_history 
		SET operation_type = 'transfer' 
		WHERE from_address != ? 
		  AND to_address != ?
	`, zeroAddress, zeroAddress)
	if err != nil {
		log.Printf("更新 transfer 记录失败: %v", err)
	} else {
		rows, _ := result.RowsAffected()
		log.Printf("更新了 %d 条 transfer 记录", rows)
	}

	// 添加索引
	_, err = db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_operation_type 
		ON balance_history(operation_type)
	`)
	if err != nil {
		// MySQL 不支持 IF NOT EXISTS，忽略错误
		log.Printf("创建索引（可能已存在）: %v", err)
	} else {
		log.Println("索引 idx_operation_type 创建成功")
	}

	log.Println("数据库迁移完成！")
}
