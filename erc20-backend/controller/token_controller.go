package controller

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"erc20-backend/service"
)

// TokenController 代币操作控制器
type TokenController struct {
	tokenService *service.TokenService
}

// NewTokenController 创建代币操作控制器
func NewTokenController(tokenService *service.TokenService) *TokenController {
	return &TokenController{
		tokenService: tokenService,
	}
}

// GetTokenInfo 获取代币信息
func (c *TokenController) GetTokenInfo(ctx context.Context) (map[string]interface{}, error) {
	return c.tokenService.GetTokenInfo(ctx)
}

// GetBalance 获取地址的代币余额
func (c *TokenController) GetBalance(ctx context.Context, address string) (*big.Int, error) {
	return c.tokenService.GetBalance(ctx, address)
}

// PrepareMint 准备 mint 交易
func (c *TokenController) PrepareMint(ctx context.Context, to string, amount string) (map[string]interface{}, error) {
	amountBig, ok := new(big.Int).SetString(amount, 10)
	if !ok {
		return nil, fmt.Errorf("无效的金额: %s", amount)
	}

	toAddr := common.HexToAddress(to)
	return c.tokenService.PrepareTransaction(ctx, "mint", []interface{}{toAddr, amountBig})
}

// PrepareTransfer 准备 transfer 交易
func (c *TokenController) PrepareTransfer(ctx context.Context, to string, amount string) (map[string]interface{}, error) {
	amountBig, ok := new(big.Int).SetString(amount, 10)
	if !ok {
		return nil, fmt.Errorf("无效的金额: %s", amount)
	}

	toAddr := common.HexToAddress(to)
	return c.tokenService.PrepareTransaction(ctx, "transfer", []interface{}{toAddr, amountBig})
}

// PrepareBurn 准备 burn 交易
func (c *TokenController) PrepareBurn(ctx context.Context, amount string) (map[string]interface{}, error) {
	amountBig, ok := new(big.Int).SetString(amount, 10)
	if !ok {
		return nil, fmt.Errorf("无效的金额: %s", amount)
	}

	return c.tokenService.PrepareTransaction(ctx, "burn", []interface{}{amountBig})
}

// GetOwner 获取合约所有者地址
func (c *TokenController) GetOwner(ctx context.Context) (string, error) {
	return c.tokenService.GetOwner(ctx)
}

