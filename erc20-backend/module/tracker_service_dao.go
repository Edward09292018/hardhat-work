package module

import (
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

// TrackerService 事件追踪服务类型定义
// 注意：这是类型定义，实际实现应该在 service 包中
type TrackerService struct {
	Client       *ethclient.Client
	ContractAddr common.Address
	ABI          abi.ABI
}
