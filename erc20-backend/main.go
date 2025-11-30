package main

import (
	"flag"
	"fmt"
	"log"

	"erc20-backend/server"
	"erc20-backend/utils"
)

func main() {
	// 命令行参数
	configPath := flag.String("config", "config.json", "配置文件路径")
	rebuildOnly := flag.Bool("rebuild-only", false, "仅重建历史余额，不监听新事件")
	flag.Parse()

	// 加载配置
	cfg, err := utils.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 打印配置信息
	fmt.Printf("=== ERC20 事件追踪服务 ===\n")
	fmt.Printf("RPC URL: %s\n", cfg.RPCURL)
	fmt.Printf("合约地址: %s\n", cfg.ContractAddr)
	fmt.Printf("链 ID: %d\n", cfg.ChainID)
	fmt.Printf("MySQL: %s:%d/%s\n", cfg.MySQL.Host, cfg.MySQL.Port, cfg.MySQL.Database)
	fmt.Printf("Redis: %s:%d\n", cfg.Redis.Host, cfg.Redis.Port)
	fmt.Println()

	// 创建服务器
	srv, err := server.NewServer(cfg)
	if err != nil {
		log.Fatalf("创建服务器失败: %v", err)
	}
	defer srv.Close()

	// 启动服务器
	if err := srv.Start(*rebuildOnly); err != nil {
		log.Fatalf("启动服务器失败: %v", err)
	}
}
