package utils

import (
	"encoding/json"
	"fmt"
	"os"

	"erc20-backend/module"
)

// LoadConfig 从文件加载配置
func LoadConfig(configPath string) (*module.Config, error) {
	// 默认配置
	cfg := &module.Config{
		RPCURL:             "http://127.0.0.1:8545",
		ContractAddr:       "0x5FbDB2315678afecb367f032d93F642f64180aa3",
		StartBlock:         0,
		ChainID:            1337,
		ConfirmationBlocks: 6, // 默认6个区块确认，防止区块链回滚
		MySQL: module.MySQLConfig{
			Host:            "127.0.0.1",
			Port:            3306,
			User:            "root",
			Password:        "",
			Database:        "erc20_tracker",
			Charset:         "utf8mb4",
			MaxOpenConns:    100,
			MaxIdleConns:    10,
			ConnMaxLifetime: 3600, // 1小时
			ConnMaxIdleTime: 600,  // 10分钟
			Timeout:         10,   // 10秒
			ReadTimeout:     30,   // 30秒
			WriteTimeout:    30,   // 30秒
		},
		Redis: module.RedisConfig{
			Host:                 "127.0.0.1",
			Port:                 6379,
			Password:             "",
			DB:                   0,
			BloomFilterKey:       "bloom:attack:filter",
			BloomFilterSize:      1000000, // 预期100万个元素
			BloomFilterErrorRate: 0.001,   // 0.1% 误判率
		},
		Schedule: module.ScheduleConfig{
			EnablePointsCalculation: true,
			PointsCalculationCron:   "0 * * * *", // 每小时的第0分钟执行（每小时一次）
			EnablePrintStatus:       true,
			PrintStatusCron:         "*/30 * * * *", // 每30分钟执行一次
		},
	}

	// 如果配置文件存在，则加载
	if _, err := os.Stat(configPath); err == nil {
		data, err := os.ReadFile(configPath)
		if err != nil {
			return nil, fmt.Errorf("读取配置文件失败: %v", err)
		}

		if err := json.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("解析配置文件失败: %v", err)
		}
	}

	// 环境变量覆盖
	if rpcURL := os.Getenv("RPC_URL"); rpcURL != "" {
		cfg.RPCURL = rpcURL
	}
	if contractAddr := os.Getenv("CONTRACT_ADDR"); contractAddr != "" {
		cfg.ContractAddr = contractAddr
	}

	return cfg, nil
}

// SaveConfig 保存配置到文件
func SaveConfig(cfg *module.Config, configPath string) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath, data, 0644)
}

