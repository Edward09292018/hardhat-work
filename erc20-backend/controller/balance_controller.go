package controller

import (
	"fmt"
	"math/big"

	"erc20-backend/mapper"
	"erc20-backend/module"
	"erc20-backend/service"
)

// BalanceController 余额控制器
type BalanceController struct {
	balanceService       *service.BalanceService
	balanceHistoryMapper *mapper.BalanceHistoryMapper
}

// NewBalanceController 创建余额控制器
func NewBalanceController(balanceService *service.BalanceService) *BalanceController {
	return &BalanceController{
		balanceService: balanceService,
	}
}

// SetBalanceHistoryMapper 设置 BalanceHistoryMapper（用于获取历史记录）
func (c *BalanceController) SetBalanceHistoryMapper(balanceHistoryMapper *mapper.BalanceHistoryMapper) {
	c.balanceHistoryMapper = balanceHistoryMapper
}

// GetBalance 获取用户余额
func (c *BalanceController) GetBalance(address string) (*big.Int, error) {
	return c.balanceService.GetBalance(address), nil
}

// GetAllBalances 获取所有用户余额
func (c *BalanceController) GetAllBalances() (map[string]*big.Int, error) {
	return c.balanceService.GetAllBalances(), nil
}

// PrintBalances 打印所有余额
func (c *BalanceController) PrintBalances() {
	c.balanceService.PrintBalances()
}

// GetBalanceHistory 获取用户余额变动历史
func (c *BalanceController) GetBalanceHistory(address string, limit int) ([]*module.BalanceHistoryRecord, error) {
	if c.balanceHistoryMapper == nil {
		return nil, fmt.Errorf("BalanceHistoryMapper 未设置")
	}
	return c.balanceHistoryMapper.GetBalanceHistory(address, limit)
}
