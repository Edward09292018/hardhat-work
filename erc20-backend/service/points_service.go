package service

import (
	"database/sql"
	"fmt"
	"log"
	"math/big"
	"time"

	"erc20-backend/mapper"
)

// PointsService 积分计算服务
type PointsService struct {
	userBalanceMapper    *mapper.UserBalanceMapper
	balanceHistoryMapper *mapper.BalanceHistoryMapper
	userPointsMapper     *mapper.UserPointsMapper
	pointsHistoryMapper  *mapper.PointsHistoryMapper
}

// NewPointsService 创建积分计算服务
func NewPointsService(userBalanceMapper *mapper.UserBalanceMapper, balanceHistoryMapper *mapper.BalanceHistoryMapper, userPointsMapper *mapper.UserPointsMapper, pointsHistoryMapper *mapper.PointsHistoryMapper) *PointsService {
	return &PointsService{
		userBalanceMapper:    userBalanceMapper,
		balanceHistoryMapper: balanceHistoryMapper,
		userPointsMapper:     userPointsMapper,
		pointsHistoryMapper:  pointsHistoryMapper,
	}
}

// CalculatePointsForAllUsers 为所有用户计算积分（公开方法，供定时任务调用）
func (s *PointsService) CalculatePointsForAllUsers() error {
	// 获取所有用户余额
	balances, err := s.userBalanceMapper.GetAllUserBalances()
	if err != nil {
		log.Printf("获取用户余额失败: %v", err)
		return fmt.Errorf("获取用户余额失败: %v", err)
	}

	if len(balances) == 0 {
		log.Println("没有用户需要计算积分")
		return nil
	}

	log.Printf("开始为 %d 个用户计算积分...", len(balances))

	successCount := 0
	errorCount := 0

	for address, balance := range balances {
		if balance.Cmp(big.NewInt(0)) <= 0 {
			continue
		}

		totalPoints, err := s.CalculateAndUpdatePoints(address, balance)
		if err != nil {
			log.Printf("计算用户 %s 积分失败: %v", address, err)
			errorCount++
			continue
		}

		successCount++
		log.Printf("用户 %s: 余额=%s, 总积分=%s", address, balance.String(), totalPoints.String())
	}

	log.Printf("积分计算完成: 成功 %d, 失败 %d", successCount, errorCount)
	return nil
}

// CalculatePointsForUser 为单个用户计算积分
func (s *PointsService) CalculatePointsForUser(address string) (*big.Int, error) {
	balance, err := s.userBalanceMapper.GetUserBalance(address)
	if err != nil {
		return nil, fmt.Errorf("获取用户余额失败: %v", err)
	}

	if balance.Cmp(big.NewInt(0)) <= 0 {
		return big.NewInt(0), nil
	}

	return s.CalculateAndUpdatePoints(address, balance)
}

// CalculateAndUpdatePoints 计算并更新用户积分（业务逻辑）
// 基于余额变化记录计算积分，考虑用户的余额变化时间段
// 计算公式：积分 = 余额 * 0.05 * (持有时间分钟数) / 60
// 例如：15:00有0个token，15:10有100个token，15:30有200个token，16:00计算积分
// 结果：100 * 0.05 * 20/60 + 200 * 0.05 * 30/60
func (s *PointsService) CalculateAndUpdatePoints(address string, currentBalance *big.Int) (*big.Int, error) {
	// 获取上次计算积分的时间
	lastCalculatedAt, err := s.userPointsMapper.GetLastCalculatedTime(address)
	now := time.Now()
	if err == sql.ErrNoRows {
		// 如果没有记录，从一小时前开始计算
		lastCalculatedAt = now.Add(-1 * time.Hour)
	} else if err != nil {
		return nil, fmt.Errorf("查询上次计算时间失败: %v", err)
	}

	// 获取从上次计算时间到现在的所有余额变化记录
	historyItems, err := s.balanceHistoryMapper.GetBalanceHistoryByTimeRange(address, lastCalculatedAt, now)
	if err != nil {
		return nil, fmt.Errorf("查询余额历史失败: %v", err)
	}

	// 获取当前总积分
	currentPoints, err := s.userPointsMapper.GetUserPoints(address)
	if err != nil {
		currentPoints = big.NewInt(0)
	}

	// 获取上次计算时的余额（从积分历史表或余额历史表）
	lastBalance, err := s.pointsHistoryMapper.GetLastCalculatedBalance(address)
	if err != nil || lastBalance.Cmp(big.NewInt(0)) == 0 {
		// 如果积分历史表没有记录，尝试从余额历史表获取上次计算时间之前的最后一条记录
		lastBalance, err = s.balanceHistoryMapper.GetLastBalanceBeforeTime(address, lastCalculatedAt)
		if err != nil {
			lastBalance = big.NewInt(0)
		}
	}

	var totalNewPoints = big.NewInt(0)
	var segmentStartTime = lastCalculatedAt
	var hasHistory = false

	// 遍历所有余额变化记录，按时间段计算积分
	// 每个时间段使用变化后的余额（balance_after）
	for _, item := range historyItems {
		hasHistory = true
		balanceAfter := item.BalanceAfter
		createdAt := item.CreatedAt

		// 计算上一个时间段的积分
		// 时间段：从 segmentStartTime 到 createdAt
		// 使用上一个余额（lastBalance）计算这个时间段的积分
		duration := createdAt.Sub(segmentStartTime)
		minutes := duration.Minutes()

		if minutes > 0 && lastBalance.Cmp(big.NewInt(0)) > 0 {
			// 积分 = 余额 * 0.05 * (分钟数) / 60
			// 使用 big.Float 进行精确计算
			balanceFloat := new(big.Float).SetInt(lastBalance)
			pointsFloat := new(big.Float).Mul(balanceFloat, big.NewFloat(0.05))
			pointsFloat.Mul(pointsFloat, big.NewFloat(minutes))
			pointsFloat.Quo(pointsFloat, big.NewFloat(60))

			// 转换为 big.Int（保留整数部分）
			points, _ := pointsFloat.Int(nil)
			totalNewPoints.Add(totalNewPoints, points)
		}

		// 更新为新的余额和时间点，用于下一个时间段的计算
		lastBalance.Set(balanceAfter)
		segmentStartTime = createdAt
	}

	// 计算从最后一条记录到现在的积分（或从上次计算时间到现在，如果没有历史记录）
	var finalSegmentStartTime = segmentStartTime
	var finalBalance = lastBalance

	if !hasHistory {
		// 如果没有余额变化记录，使用上次的余额计算整个时间段
		finalSegmentStartTime = lastCalculatedAt
		if lastBalance.Cmp(big.NewInt(0)) == 0 {
			// 如果上次余额为0，使用当前余额
			finalBalance = currentBalance
		}
	}

	// 计算最后一段时间的积分
	duration := now.Sub(finalSegmentStartTime)
	minutes := duration.Minutes()

	if minutes > 0 && finalBalance.Cmp(big.NewInt(0)) > 0 {
		// 积分 = 余额 * 0.05 * (分钟数) / 60
		balanceFloat := new(big.Float).SetInt(finalBalance)
		pointsFloat := new(big.Float).Mul(balanceFloat, big.NewFloat(0.05))
		pointsFloat.Mul(pointsFloat, big.NewFloat(minutes))
		pointsFloat.Quo(pointsFloat, big.NewFloat(60))

		points, _ := pointsFloat.Int(nil)
		totalNewPoints.Add(totalNewPoints, points)
	}

	// 更新总积分
	newTotalPoints := new(big.Int).Add(currentPoints, totalNewPoints)

	// 更新积分表
	if err := s.userPointsMapper.UpdateUserPoints(address, newTotalPoints, now, now); err != nil {
		return nil, err
	}

	// 记录积分计算历史
	if err := s.pointsHistoryMapper.InsertPointsHistory(address, currentBalance, totalNewPoints, now); err != nil {
		return nil, err
	}

	return newTotalPoints, nil
}

// GetUserPoints 获取用户积分
func (s *PointsService) GetUserPoints(address string) (*big.Int, error) {
	return s.userPointsMapper.GetUserPoints(address)
}

// GetAllUserPoints 获取所有用户积分
func (s *PointsService) GetAllUserPoints() (map[string]*big.Int, error) {
	return s.userPointsMapper.GetAllUserPoints()
}

// PrintAllPoints 打印所有用户积分
func (s *PointsService) PrintAllPoints() {
	points, err := s.GetAllUserPoints()
	if err != nil {
		log.Printf("获取积分失败: %v", err)
		return
	}

	fmt.Println("\n=== 当前所有用户积分 ===")
	if len(points) == 0 {
		fmt.Println("暂无积分记录")
		return
	}

	for address, point := range points {
		if point.Cmp(big.NewInt(0)) > 0 {
			fmt.Printf("地址: %s\n", address)
			fmt.Printf("总积分: %s\n", point.String())
			fmt.Println("---")
		}
	}
}

// InitializeUserPoints 初始化用户积分记录（如果不存在）
func (s *PointsService) InitializeUserPoints(address string, now time.Time) error {
	// 先检查是否已存在
	_, err := s.userPointsMapper.GetUserPoints(address)
	if err == nil {
		// 已存在，不初始化
		return nil
	}
	
	// 不存在，创建新记录
	return s.userPointsMapper.UpdateUserPoints(address, big.NewInt(0), now, now)
}
