package service

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"erc20-backend/module"
	"erc20-backend/utils"
)

// TrackerService 事件追踪服务
type TrackerService struct {
	client       *ethclient.Client
	contractAddr common.Address
	abi          abi.ABI
	balanceSvc   *BalanceService
	bloomFilter  *utils.BloomFilter
	config       *module.Config
}

// NewTrackerService 创建事件追踪服务
func NewTrackerService(cfg *module.Config, balanceSvc *BalanceService, bloomFilter *utils.BloomFilter) (*TrackerService, error) {
	// 连接到以太坊节点
	client, err := ethclient.Dial(cfg.RPCURL)
	if err != nil {
		return nil, fmt.Errorf("连接以太坊节点失败: %v", err)
	}

	// 解析合约地址
	contractAddr := common.HexToAddress(cfg.ContractAddr)

	// ERC20 Transfer 事件 ABI
	transferEventABI := `[{"anonymous":false,"inputs":[{"indexed":true,"internalType":"address","name":"from","type":"address"},{"indexed":true,"internalType":"address","name":"to","type":"address"},{"indexed":false,"internalType":"uint256","name":"value","type":"uint256"}],"name":"Transfer","type":"event"}]`

	parsedABI, err := abi.JSON(strings.NewReader(transferEventABI))
	if err != nil {
		return nil, fmt.Errorf("解析 ABI 失败: %v", err)
	}

	return &TrackerService{
		client:       client,
		contractAddr: contractAddr,
		abi:          parsedABI,
		balanceSvc:   balanceSvc,
		bloomFilter:  bloomFilter,
		config:       cfg,
	}, nil
}

// RebuildBalancesFromHistory 从历史区块重建余额
// 注意：历史重建时，只处理已确认的区块（当前区块 - 确认区块数）
func (s *TrackerService) RebuildBalancesFromHistory(ctx context.Context, fromBlock uint64) error {
	log.Printf("开始从区块 %d 重建余额...", fromBlock)

	// 获取当前区块号
	currentBlock, err := s.client.BlockNumber(ctx)
	if err != nil {
		return fmt.Errorf("获取当前区块号失败: %v", err)
	}

	if fromBlock == 0 {
		// 如果未指定起始区块，尝试获取合约部署区块
		// 这里简化处理，从当前区块往前查询
		fromBlock = 1
	}

	// 只处理已确认的区块，避免处理可能回滚的区块
	// 安全区块范围：从 fromBlock 到 (currentBlock - ConfirmationBlocks)
	safeEndBlock := currentBlock
	if currentBlock > s.config.ConfirmationBlocks {
		safeEndBlock = currentBlock - s.config.ConfirmationBlocks
	}

	if fromBlock > safeEndBlock {
		log.Printf("警告：起始区块 %d 大于安全结束区块 %d（当前区块 %d - 确认数 %d），无法重建",
			fromBlock, safeEndBlock, currentBlock, s.config.ConfirmationBlocks)
		return fmt.Errorf("起始区块太新，需要等待更多确认")
	}

	log.Printf("扫描区块范围: %d - %d（安全范围，已排除最后 %d 个未确认区块）",
		fromBlock, safeEndBlock, s.config.ConfirmationBlocks)

	// 创建查询过滤器（只查询已确认的区块）
	query := ethereum.FilterQuery{
		FromBlock: new(big.Int).SetUint64(fromBlock),
		ToBlock:   new(big.Int).SetUint64(safeEndBlock),
		Addresses: []common.Address{s.contractAddr},
		Topics: [][]common.Hash{
			{s.abi.Events["Transfer"].ID}, // Transfer 事件签名
		},
	}

	// 查询历史日志
	logs, err := s.client.FilterLogs(ctx, query)
	if err != nil {
		return fmt.Errorf("查询历史日志失败: %v", err)
	}

	log.Printf("找到 %d 个 Transfer 事件", len(logs))

	// 处理每个事件
	for _, vLog := range logs {
		if err := s.processTransferEvent(ctx, vLog); err != nil {
			log.Printf("处理事件失败 (区块 %d): %v", vLog.BlockNumber, err)
			continue
		}
	}

	log.Printf("余额重建完成！")
	return nil
}

// processTransferEvent 处理单个 Transfer 事件
// 注意：此方法假设事件已经达到确认区块数，不进行确认检查
func (s *TrackerService) processTransferEvent(ctx context.Context, vLog types.Log) error {
	// Transfer 事件结构：Transfer(address indexed from, address indexed to, uint256 value)
	// Topics[0] = 事件签名哈希
	// Topics[1] = from (indexed)
	// Topics[2] = to (indexed)
	// Data = value (非 indexed)

	if len(vLog.Topics) < 3 {
		return fmt.Errorf("事件主题数量不足，期望至少3个，实际: %d", len(vLog.Topics))
	}

	// 从 Topics 中提取 indexed 参数
	from := common.BytesToAddress(vLog.Topics[1].Bytes())
	to := common.BytesToAddress(vLog.Topics[2].Bytes())

	// 从 Data 中提取 value（非 indexed 参数）
	// Data 是 32 字节的 uint256
	if len(vLog.Data) < 32 {
		return fmt.Errorf("事件数据长度不足，期望至少32字节，实际: %d", len(vLog.Data))
	}

	value := new(big.Int).SetBytes(vLog.Data)

	// 获取交易哈希
	txHash := vLog.TxHash.Hex()

	// 使用布隆过滤器检查是否是攻击（基于交易哈希）
	isAttack, err := s.bloomFilter.IsAttack(ctx, txHash)
	if err != nil {
		log.Printf("布隆过滤器检查失败: %v", err)
		// 继续处理，不阻断正常流程
	} else if isAttack {
		log.Printf("检测到可能的攻击交易，已拦截: %s", txHash)
		return nil // 拦截攻击，不处理
	}

	// 识别操作类型
	zeroAddress := common.HexToAddress("0x0000000000000000000000000000000000000000")
	var operationType string
	if from == zeroAddress {
		operationType = "Mint"
	} else if to == zeroAddress {
		operationType = "Burn"
	} else {
		operationType = "Transfer"
	}

	// 更新余额（带交易信息，用于记录到数据库）
	s.balanceSvc.UpdateBalanceWithTxInfo(
		from.Hex(),
		to.Hex(),
		value,
		vLog.BlockNumber,
		txHash,
	)

	log.Printf("%s 事件 (区块 %d, 交易 %s): %s -> %s, 数量: %s",
		operationType,
		vLog.BlockNumber,
		txHash,
		from.Hex(),
		to.Hex(),
		value.String(),
	)

	return nil
}

// isEventConfirmed 检查事件是否已达到确认区块数
func (s *TrackerService) isEventConfirmed(ctx context.Context, eventBlockNumber uint64) (bool, error) {
	currentBlock, err := s.client.BlockNumber(ctx)
	if err != nil {
		return false, fmt.Errorf("获取当前区块号失败: %v", err)
	}

	// 检查事件区块号 + 确认区块数 <= 当前区块号
	confirmed := eventBlockNumber+s.config.ConfirmationBlocks <= currentBlock
	return confirmed, nil
}

// WatchNewEvents 监听新事件，等待6个区块确认后再处理，防止区块链回滚
func (s *TrackerService) WatchNewEvents(ctx context.Context) error {
	log.Printf("开始监听新的 Transfer 事件（等待 %d 个区块确认）...", s.config.ConfirmationBlocks)

	// 创建订阅
	query := ethereum.FilterQuery{
		Addresses: []common.Address{s.contractAddr},
		Topics: [][]common.Hash{
			{s.abi.Events["Transfer"].ID},
		},
	}

	logsChan := make(chan types.Log)
	sub, err := s.client.SubscribeFilterLogs(ctx, query, logsChan)
	if err != nil {
		return fmt.Errorf("订阅事件失败: %v", err)
	}
	defer sub.Unsubscribe()

	// 待处理事件队列：存储等待确认的事件
	pendingEvents := make(map[string]types.Log) // key: txHash+blockNumber

	// 启动定期检查协程，处理已确认的事件
	ticker := time.NewTicker(10 * time.Second) // 每10秒检查一次
	defer ticker.Stop()

	go func() {
		for {
			select {
			case <-ticker.C:
				// 检查待处理事件是否已确认
				for key, vLog := range pendingEvents {
					confirmed, err := s.isEventConfirmed(ctx, vLog.BlockNumber)
					if err != nil {
						log.Printf("检查事件确认状态失败: %v", err)
						continue
					}

					if confirmed {
						// 事件已确认，处理它
						log.Printf("事件已确认（区块 %d，确认数: %d），开始处理...", 
							vLog.BlockNumber, s.config.ConfirmationBlocks)
						
						if err := s.processTransferEvent(ctx, vLog); err != nil {
							log.Printf("处理已确认事件失败: %v", err)
						} else {
							log.Printf("已处理确认的 Transfer 事件（区块 %d）", vLog.BlockNumber)
						}

						// 从待处理队列中移除
						delete(pendingEvents, key)
					}
				}

			case <-ctx.Done():
				return
			}
		}
	}()

	// 主循环：接收新事件并加入待处理队列
	for {
		select {
		case err := <-sub.Err():
			log.Printf("订阅错误: %v", err)
			// 重新订阅
			time.Sleep(5 * time.Second)
			return s.WatchNewEvents(ctx)

		case vLog := <-logsChan:
			// 将新事件加入待处理队列，等待确认
			key := fmt.Sprintf("%s-%d", vLog.TxHash.Hex(), vLog.BlockNumber)
			pendingEvents[key] = vLog
			
			currentBlock, err := s.client.BlockNumber(ctx)
			if err != nil {
				log.Printf("获取当前区块号失败: %v", err)
				currentBlock = 0
			}
			
			blocksToWait := s.config.ConfirmationBlocks
			if vLog.BlockNumber+s.config.ConfirmationBlocks > currentBlock {
				blocksToWait = vLog.BlockNumber + s.config.ConfirmationBlocks - currentBlock
			}
			
			log.Printf("收到新 Transfer 事件（区块 %d，交易 %s），等待 %d 个区块确认（当前区块: %d）...",
				vLog.BlockNumber, vLog.TxHash.Hex(), blocksToWait, currentBlock)

		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// GetClient 获取以太坊客户端（用于其他服务从链上查询）
func (s *TrackerService) GetClient() *ethclient.Client {
	return s.client
}

// Close 关闭连接
func (s *TrackerService) Close() {
	if s.client != nil {
		s.client.Close()
	}
}

