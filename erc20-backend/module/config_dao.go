package module

// Config 配置类型定义
// 注意：这是类型定义，实际使用在 config 包中
type Config struct {
	RPCURL             string         `json:"rpc_url"`
	ContractAddr       string         `json:"contract_addr"`
	StartBlock         uint64         `json:"start_block"` // 从哪个区块开始追踪，0 表示从合约部署区块开始
	ChainID            int64          `json:"chain_id"`
	ConfirmationBlocks uint64         `json:"confirmation_blocks"` // 区块确认数，默认6，确保区块链不回滚
	MySQL              MySQLConfig    `json:"mysql"`
	Redis              RedisConfig    `json:"redis"`
	Schedule           ScheduleConfig `json:"schedule"` // 定时任务配置
}
