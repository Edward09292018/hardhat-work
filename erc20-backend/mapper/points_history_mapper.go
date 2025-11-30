package mapper

import (
	"database/sql"
	"fmt"
	"math/big"
	"time"

	"erc20-backend/module"
)

// PointsHistoryMapper 积分历史数据映射器（只负责 points_history 表操作）
type PointsHistoryMapper struct {
	conn *module.Connection
}

// NewPointsHistoryMapper 创建积分历史数据映射器
func NewPointsHistoryMapper(conn *module.Connection) *PointsHistoryMapper {
	return &PointsHistoryMapper{conn: conn}
}

// GetLastCalculatedBalance 获取上次计算积分时的余额（从积分历史表）
func (m *PointsHistoryMapper) GetLastCalculatedBalance(address string) (*big.Int, error) {
	var balanceStr string
	query := `
	SELECT balance FROM points_history 
	WHERE address = ? 
	ORDER BY calculated_at DESC 
	LIMIT 1
	`

	err := m.conn.DB.QueryRow(query, address).Scan(&balanceStr)
	if err != nil {
		if err == sql.ErrNoRows {
			// 如果没有历史记录，返回0
			return big.NewInt(0), nil
		}
		return nil, fmt.Errorf("查询上次余额失败: %v", err)
	}

	balance := new(big.Int)
	balance, ok := balance.SetString(balanceStr, 10)
	if !ok {
		return big.NewInt(0), nil
	}

	return balance, nil
}

// InsertPointsHistory 记录积分计算历史
func (m *PointsHistoryMapper) InsertPointsHistory(address string, balance, pointsEarned *big.Int, calculatedAt time.Time) error {
	query := `
	INSERT INTO points_history (address, balance, points_earned, calculated_at)
	VALUES (?, ?, ?, ?)
	`

	_, err := m.conn.DB.Exec(query,
		address,
		balance.String(),
		pointsEarned.String(),
		calculatedAt,
	)

	if err != nil {
		return fmt.Errorf("记录积分历史失败: %v", err)
	}

	return nil
}

