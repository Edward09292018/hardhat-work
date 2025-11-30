package service

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"erc20-backend/mapper"
	"erc20-backend/module"
)

// BalanceService 余额服务
type BalanceService struct {
	mu                  sync.RWMutex
	balances            map[string]*big.Int // address -> balance
	userBalanceMapper   *mapper.UserBalanceMapper
	balanceHistoryMapper *mapper.BalanceHistoryMapper
	client              *ethclient.Client
	contractAddr        common.Address
	abi                 abi.ABI
}

// NewBalanceService 创建余额服务
func NewBalanceService(userBalanceMapper *mapper.UserBalanceMapper, balanceHistoryMapper *mapper.BalanceHistoryMapper) *BalanceService {
	return &BalanceService{
		balances:             make(map[string]*big.Int),
		userBalanceMapper:    userBalanceMapper,
		balanceHistoryMapper: balanceHistoryMapper,
	}
}

// SetContractInfo 设置合约信息（用于从链上查询余额）
func (s *BalanceService) SetContractInfo(client *ethclient.Client, contractAddr string) error {
	addr := common.HexToAddress(contractAddr)
	if addr == common.HexToAddress("0x0") {
		return fmt.Errorf("无效的合约地址: %s", contractAddr)
	}

	// ERC20 balanceOf ABI
	balanceOfABI := `[{"constant":true,"inputs":[{"name":"_owner","type":"address"}],"name":"balanceOf","outputs":[{"name":"balance","type":"uint256"}],"type":"function"}]`
	
	parsedABI, err := abi.JSON(strings.NewReader(balanceOfABI))
	if err != nil {
		return fmt.Errorf("解析 ABI 失败: %v", err)
	}

	s.client = client
	s.contractAddr = addr
	s.abi = parsedABI
	return nil
}

// UpdateBalance 更新余额（从 Transfer 事件）
func (s *BalanceService) UpdateBalance(from, to string, amount *big.Int) {
	s.UpdateBalanceWithTxInfo(from, to, amount, 0, "")
}

// UpdateBalanceWithTxInfo 更新余额（带交易信息，用于记录到数据库）
func (s *BalanceService) UpdateBalanceWithTxInfo(from, to string, amount *big.Int, blockNumber uint64, txHash string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 识别操作类型
	zeroAddress := "0x0000000000000000000000000000000000000000"
	var operationType string
	if from == zeroAddress {
		operationType = module.OperationTypeMint // 铸造：from 为零地址
	} else if to == zeroAddress {
		operationType = module.OperationTypeBurn // 销毁：to 为零地址
	} else {
		operationType = module.OperationTypeTransfer // 转账：from 和 to 都不是零地址
	}

	// 记录发送方余额变化
	if from != zeroAddress {
		if s.balances[from] == nil {
			s.balances[from] = new(big.Int)
		}
		balanceBefore := new(big.Int).Set(s.balances[from])
		s.balances[from].Sub(s.balances[from], amount)
		balanceAfter := new(big.Int).Set(s.balances[from])

		// 记录到数据库
		if s.balanceHistoryMapper != nil {
			if err := s.balanceHistoryMapper.RecordBalanceChange(from, from, to, txHash, blockNumber, amount, balanceBefore, balanceAfter, operationType); err != nil {
				log.Printf("记录发送方余额变化失败 (%s): %v", from, err)
			}
		}
		// 更新总余额表
		if s.userBalanceMapper != nil {
			if err := s.userBalanceMapper.UpdateUserBalance(from, balanceAfter); err != nil {
				log.Printf("更新发送方余额表失败 (%s): %v", from, err)
			}
		}
	}

	// 记录接收方余额变化
	if to != zeroAddress {
		if s.balances[to] == nil {
			s.balances[to] = new(big.Int)
		}
		balanceBefore := new(big.Int).Set(s.balances[to])
		s.balances[to].Add(s.balances[to], amount)
		balanceAfter := new(big.Int).Set(s.balances[to])

		// 记录到数据库
		if s.balanceHistoryMapper != nil {
			if err := s.balanceHistoryMapper.RecordBalanceChange(to, from, to, txHash, blockNumber, amount, balanceBefore, balanceAfter, operationType); err != nil {
				log.Printf("记录接收方余额变化失败 (%s): %v", to, err)
			}
		}
		// 更新总余额表
		if s.userBalanceMapper != nil {
			if err := s.userBalanceMapper.UpdateUserBalance(to, balanceAfter); err != nil {
				log.Printf("更新接收方余额表失败 (%s): %v", to, err)
			}
		}
	}
}

// GetBalance 获取地址余额（优先从数据库加载，如果数据库没有则从链上查询）
func (s *BalanceService) GetBalance(address string) *big.Int {
	// 优先从数据库加载，确保数据是最新的
	if s.userBalanceMapper != nil {
		dbBalance, err := s.userBalanceMapper.GetUserBalance(address)
		if err == nil && dbBalance != nil {
			// 如果数据库中有记录（即使为0），也返回数据库的值
			// 因为0可能表示确实没有余额，或者从未交互过
			return dbBalance
		}
		// 如果数据库查询出错（如地址不存在），继续尝试其他方式
	}

	// 如果数据库没有记录，尝试从链上实时查询
	if s.client != nil && s.contractAddr != common.HexToAddress("0x0") {
		chainBalance, err := s.getBalanceFromChain(address)
		if err == nil {
			log.Printf("从链上查询到地址 %s 的余额: %s", address, chainBalance.String())
			return chainBalance
		}
		log.Printf("从链上查询余额失败 (%s): %v", address, err)
	}

	// 如果链上查询也失败，返回内存数据
	s.mu.RLock()
	defer s.mu.RUnlock()

	if balance, exists := s.balances[address]; exists {
		return new(big.Int).Set(balance)
	}
	
	// 如果都没有，返回0
	return big.NewInt(0)
}

// getBalanceFromChain 从链上查询代币余额
func (s *BalanceService) getBalanceFromChain(address string) (*big.Int, error) {
	ctx := context.Background()
	addr := common.HexToAddress(address)
	
	// 调用合约的 balanceOf 方法
	data, err := s.abi.Pack("balanceOf", addr)
	if err != nil {
		return nil, fmt.Errorf("打包调用数据失败: %v", err)
	}

	// 调用合约
	result, err := s.client.CallContract(ctx, ethereum.CallMsg{
		To:   &s.contractAddr,
		Data: data,
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("调用合约失败: %v", err)
	}

	// 解析返回值
	var balance *big.Int
	err = s.abi.UnpackIntoInterface(&balance, "balanceOf", result)
	if err != nil {
		return nil, fmt.Errorf("解析返回值失败: %v", err)
	}

	return balance, nil
}

// SaveUserBalance 保存用户余额到数据库（不记录历史）
func (s *BalanceService) SaveUserBalance(address string, balance *big.Int) error {
	if s.userBalanceMapper != nil {
		return s.userBalanceMapper.UpdateUserBalance(address, balance)
	}
	return fmt.Errorf("UserBalanceMapper 未设置")
}

// GetAllBalances 获取所有非零余额（从数据库加载）
func (s *BalanceService) GetAllBalances() map[string]*big.Int {
	// 优先从数据库加载，确保数据是最新的
	if s.userBalanceMapper != nil {
		dbBalances, err := s.userBalanceMapper.GetAllUserBalances()
		if err != nil {
			log.Printf("从数据库加载余额失败，使用内存数据: %v", err)
			// 如果数据库加载失败，回退到内存数据
		} else {
			// 返回数据库数据（即使为空也返回，因为可能是真的没有数据）
			if len(dbBalances) > 0 {
				log.Printf("从数据库加载了 %d 个用户余额", len(dbBalances))
			}
			return dbBalances
		}
	}

	// 如果数据库没有数据或加载失败，返回内存数据
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make(map[string]*big.Int)
	for addr, balance := range s.balances {
		if balance.Cmp(big.NewInt(0)) > 0 {
			result[addr] = new(big.Int).Set(balance)
		}
	}
	if len(result) > 0 {
		log.Printf("从内存加载了 %d 个用户余额", len(result))
	}
	return result
}

// PrintBalances 打印所有余额
func (s *BalanceService) PrintBalances() {
	s.mu.RLock()
	defer s.mu.RUnlock()

	fmt.Println("\n=== 当前所有用户余额 ===")
	if len(s.balances) == 0 {
		fmt.Println("暂无余额记录")
		return
	}

	for addr, balance := range s.balances {
		if balance.Cmp(big.NewInt(0)) > 0 {
			fmt.Printf("地址: %s\n", addr)
			fmt.Printf("余额: %s\n", balance.String())
			fmt.Println("---")
		}
	}
}

