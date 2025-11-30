package service

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

// WalletService 钱包服务，用于读取区块链上的账户信息
type WalletService struct {
	client       *ethclient.Client
	balanceSvc   *BalanceService
	pointsSvc    *PointsService
}

// NewWalletService 创建钱包服务
func NewWalletService(rpcURL string, balanceSvc *BalanceService, pointsSvc *PointsService) (*WalletService, error) {
	// 连接到以太坊节点
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("连接以太坊节点失败: %v", err)
	}

	return &WalletService{
		client:     client,
		balanceSvc: balanceSvc,
		pointsSvc:  pointsSvc,
	}, nil
}

// GetETHBalance 从区块链读取ETH余额（原生币余额）
func (s *WalletService) GetETHBalance(ctx context.Context, address string) (*big.Int, error) {
	// 验证地址格式
	addr := common.HexToAddress(address)
	if addr == common.HexToAddress("0x0") {
		return nil, fmt.Errorf("无效的地址: %s", address)
	}

	// 从区块链读取余额
	balance, err := s.client.BalanceAt(ctx, addr, nil)
	if err != nil {
		return nil, fmt.Errorf("读取ETH余额失败: %v", err)
	}

	return balance, nil
}

// GetTokenBalance 获取代币余额（从数据库）
func (s *WalletService) GetTokenBalance(address string) *big.Int {
	return s.balanceSvc.GetBalance(address)
}

// GetPoints 获取积分（从数据库）
func (s *WalletService) GetPoints(address string) (*big.Int, error) {
	return s.pointsSvc.GetUserPoints(address)
}

// GetWalletInfo 获取钱包完整信息（ETH余额、代币余额、积分）
func (s *WalletService) GetWalletInfo(ctx context.Context, address string) (map[string]interface{}, error) {
	// 读取ETH余额
	ethBalance, err := s.GetETHBalance(ctx, address)
	if err != nil {
		return nil, fmt.Errorf("读取ETH余额失败: %v", err)
	}

	// 读取代币余额
	tokenBalance := s.GetTokenBalance(address)

	// 读取积分
	points, err := s.GetPoints(address)
	if err != nil {
		// 如果读取积分失败，返回0而不是错误
		points = big.NewInt(0)
	}

	return map[string]interface{}{
		"address":      address,
		"eth_balance":  ethBalance.String(),
		"token_balance": tokenBalance.String(),
		"points":       points.String(),
	}, nil
}

// SaveWalletInfo 查询并保存钱包信息到数据库（余额和积分）
func (s *WalletService) SaveWalletInfo(ctx context.Context, address string) (map[string]interface{}, error) {
	// 1. 查询代币余额（从链上实时查询，如果链上没有则从数据库查询）
	tokenBalance := s.balanceSvc.GetBalance(address)
	
	// 2. 保存代币余额到数据库（使用 BalanceService 的方法）
	// 注意：这里直接调用 UpdateUserBalance 会更新数据库，但不会触发余额历史记录
	// 如果需要记录历史，应该通过 BalanceService 的 UpdateBalanceWithTxInfo 方法
	// 但这里只是保存当前余额，不记录历史
	if err := s.balanceSvc.SaveUserBalance(address, tokenBalance); err != nil {
		return nil, fmt.Errorf("保存代币余额失败: %v", err)
	}

	// 3. 查询积分（从数据库，如果不存在则为0）
	points, err := s.pointsSvc.GetUserPoints(address)
	if err != nil {
		points = big.NewInt(0)
	}

	// 4. 初始化积分记录（如果不存在）
	now := time.Now()
	if err := s.pointsSvc.InitializeUserPoints(address, now); err != nil {
		// 如果保存失败，记录日志但不返回错误
		fmt.Printf("初始化积分记录失败 (%s): %v\n", address, err)
	}

	// 5. 查询ETH余额
	ethBalance, err := s.GetETHBalance(ctx, address)
	if err != nil {
		return nil, fmt.Errorf("读取ETH余额失败: %v", err)
	}

	return map[string]interface{}{
		"address":       address,
		"eth_balance":   ethBalance.String(),
		"token_balance": tokenBalance.String(),
		"points":        points.String(),
		"saved":         true,
	}, nil
}

// Close 关闭连接
func (s *WalletService) Close() {
	if s.client != nil {
		s.client.Close()
	}
}

