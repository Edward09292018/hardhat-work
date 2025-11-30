package controller

import (
	"math/big"

	"erc20-backend/service"
)

// PointsController 积分控制器
type PointsController struct {
	pointsService *service.PointsService
}

// NewPointsController 创建积分控制器
func NewPointsController(pointsService *service.PointsService) *PointsController {
	return &PointsController{
		pointsService: pointsService,
	}
}

// GetUserPoints 获取用户积分
func (c *PointsController) GetUserPoints(address string) (*big.Int, error) {
	return c.pointsService.GetUserPoints(address)
}

// GetAllUserPoints 获取所有用户积分
func (c *PointsController) GetAllUserPoints() (map[string]*big.Int, error) {
	return c.pointsService.GetAllUserPoints()
}

// CalculatePointsForUser 为单个用户计算积分
func (c *PointsController) CalculatePointsForUser(address string) (*big.Int, error) {
	return c.pointsService.CalculatePointsForUser(address)
}

// PrintAllPoints 打印所有用户积分
func (c *PointsController) PrintAllPoints() {
	c.pointsService.PrintAllPoints()
}
