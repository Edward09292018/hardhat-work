package controller

import (
	"context"

	"erc20-backend/service"
)

// WalletController 钱包控制器
type WalletController struct {
	walletService *service.WalletService
}

// NewWalletController 创建钱包控制器
func NewWalletController(walletService *service.WalletService) *WalletController {
	return &WalletController{
		walletService: walletService,
	}
}

// GetWalletInfo 获取钱包完整信息（ETH余额、代币余额、积分）
func (c *WalletController) GetWalletInfo(ctx context.Context, address string) (map[string]interface{}, error) {
	return c.walletService.GetWalletInfo(ctx, address)
}

// SaveWalletInfo 查询并保存钱包信息到数据库（余额和积分）
func (c *WalletController) SaveWalletInfo(ctx context.Context, address string) (map[string]interface{}, error) {
	return c.walletService.SaveWalletInfo(ctx, address)
}

