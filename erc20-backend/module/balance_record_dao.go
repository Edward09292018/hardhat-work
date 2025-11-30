package module

import (
	"math/big"
	"time"
)

// BalanceHistoryRecord 余额变动记录类型定义
// 注意：这是类型定义，实际使用在 dao 包中
type BalanceHistoryRecord struct {
	Address         string    `json:"address"`          // 用户地址
	BlockNumber     uint64    `json:"block_number"`     // 区块号
	TransactionHash string    `json:"transaction_hash"` // 交易哈希
	FromAddress     string    `json:"from_address"`     // 发送方地址
	ToAddress       string    `json:"to_address"`       // 接收方地址
	Amount          *big.Int  `json:"amount"`           // 转账金额
	OperationType   string    `json:"operation_type"`   // 操作类型: mint/burn/transfer
	BalanceBefore   *big.Int  `json:"balance_before"`   // 变动前余额
	BalanceAfter    *big.Int  `json:"balance_after"`    // 变动后余额
	CreatedAt       time.Time `json:"created_at"`       // 创建时间
}

// 操作类型常量
const (
	OperationTypeMint    = "mint"    // 铸造
	OperationTypeBurn    = "burn"    // 销毁
	OperationTypeTransfer = "transfer" // 转账
)
