package mapper

import (
	"database/sql"
	"fmt"
	"math/big"
	"time"

	"erc20-backend/module"
)

// UserPointsMapper 用户积分数据映射器（只负责 user_points 表操作）
type UserPointsMapper struct {
	conn *module.Connection
}

// NewUserPointsMapper 创建用户积分数据映射器
func NewUserPointsMapper(conn *module.Connection) *UserPointsMapper {
	return &UserPointsMapper{conn: conn}
}

// GetLastCalculatedTime 获取上次计算积分的时间
func (m *UserPointsMapper) GetLastCalculatedTime(address string) (time.Time, error) {
	var lastCalculatedAtStr string
	query := `SELECT last_calculated_at FROM user_points WHERE address = ?`
	err := m.conn.DB.QueryRow(query, address).Scan(&lastCalculatedAtStr)

	if err == sql.ErrNoRows {
		// 如果没有记录，返回零值，由调用方处理
		return time.Time{}, sql.ErrNoRows
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("查询上次计算时间失败: %v", err)
	}

	// MySQL 返回的时间格式可以直接解析
	parsedTime, err := time.Parse("2006-01-02 15:04:05", lastCalculatedAtStr)
	if err != nil {
		// 尝试 RFC3339 格式
		parsedTime, err = time.Parse(time.RFC3339, lastCalculatedAtStr)
		if err != nil {
			return time.Time{}, fmt.Errorf("解析时间失败: %v", err)
		}
	}

	return parsedTime, nil
}

// GetUserPoints 获取用户总积分
func (m *UserPointsMapper) GetUserPoints(address string) (*big.Int, error) {
	var pointsStr string
	query := `SELECT total_points FROM user_points WHERE address = ?`

	err := m.conn.DB.QueryRow(query, address).Scan(&pointsStr)
	if err == sql.ErrNoRows {
		return big.NewInt(0), nil
	}
	if err != nil {
		return nil, fmt.Errorf("查询积分失败: %v", err)
	}

	points := new(big.Int)
	points, ok := points.SetString(pointsStr, 10)
	if !ok {
		return nil, fmt.Errorf("解析积分失败: %s", pointsStr)
	}

	return points, nil
}

// GetAllUserPoints 获取所有用户积分
func (m *UserPointsMapper) GetAllUserPoints() (map[string]*big.Int, error) {
	query := `SELECT address, total_points FROM user_points WHERE total_points != '0'`

	rows, err := m.conn.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("查询所有积分失败: %v", err)
	}
	defer rows.Close()

	points := make(map[string]*big.Int)
	for rows.Next() {
		var address, pointsStr string
		if err := rows.Scan(&address, &pointsStr); err != nil {
			return nil, fmt.Errorf("扫描积分失败: %v", err)
		}

		p := new(big.Int)
		p, ok := p.SetString(pointsStr, 10)
		if !ok {
			continue
		}

		if p.Cmp(big.NewInt(0)) > 0 {
			points[address] = p
		}
	}

	return points, nil
}

// UpdateUserPoints 更新用户积分
func (m *UserPointsMapper) UpdateUserPoints(address string, totalPoints *big.Int, lastCalculatedAt, updatedAt time.Time) error {
	query := `
	INSERT INTO user_points (address, total_points, last_calculated_at, updated_at)
	VALUES (?, ?, ?, ?)
	ON DUPLICATE KEY UPDATE
		total_points = VALUES(total_points),
		last_calculated_at = VALUES(last_calculated_at),
		updated_at = VALUES(updated_at)
	`

	_, err := m.conn.DB.Exec(query,
		address,
		totalPoints.String(),
		lastCalculatedAt,
		updatedAt,
	)

	if err != nil {
		return fmt.Errorf("更新积分失败: %v", err)
	}

	return nil
}

