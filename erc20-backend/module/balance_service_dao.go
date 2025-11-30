package module

import (
	"math/big"
	"sync"
)

// BalanceService 余额服务类型定义
// 注意：这是类型定义，实际实现应该在 service 包中
type BalanceService struct {
	Mu       sync.RWMutex
	Balances map[string]*big.Int // address -> balance
}
