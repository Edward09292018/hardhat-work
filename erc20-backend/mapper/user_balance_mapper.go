package mapper

import (
	"database/sql"
	"fmt"
	"math/big"
	"time"

	"erc20-backend/module"
)

// UserBalanceMapper 用户余额数据映射器（只负责 user_balances 表操作）
type UserBalanceMapper struct {
	conn *module.Connection
}

// NewUserBalanceMapper 创建用户余额数据映射器
func NewUserBalanceMapper(conn *module.Connection) *UserBalanceMapper {
	return &UserBalanceMapper{conn: conn}
}

// UpdateUserBalance 更新用户余额
func (m *UserBalanceMapper) UpdateUserBalance(address string, balance *big.Int) error {
	query := `
	INSERT INTO user_balances (address, balance, updated_at)
	VALUES (?, ?, ?)
	ON DUPLICATE KEY UPDATE
		balance = VALUES(balance),
		updated_at = VALUES(updated_at)
	`

	_, err := m.conn.DB.Exec(query,
		address,
		balance.String(),
		time.Now(),
	)

	return err
}

// GetUserBalance 获取用户余额
func (m *UserBalanceMapper) GetUserBalance(address string) (*big.Int, error) {
	var balanceStr string
	query := `SELECT balance FROM user_balances WHERE address = ?`

	err := m.conn.DB.QueryRow(query, address).Scan(&balanceStr)
	if err != nil {
		if err == sql.ErrNoRows {
			return big.NewInt(0), nil
		}
		return nil, fmt.Errorf("查询余额失败: %v", err)
	}

	balance := new(big.Int)
	balance, ok := balance.SetString(balanceStr, 10)
	if !ok {
		return nil, fmt.Errorf("解析余额失败: %s", balanceStr)
	}

	return balance, nil
}

// GetAllUserBalances 获取所有用户余额
func (m *UserBalanceMapper) GetAllUserBalances() (map[string]*big.Int, error) {
	query := `SELECT address, balance FROM user_balances WHERE balance != '0'`

	rows, err := m.conn.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("查询所有余额失败: %v", err)
	}
	defer rows.Close()

	balances := make(map[string]*big.Int)
	for rows.Next() {
		var address, balanceStr string
		if err := rows.Scan(&address, &balanceStr); err != nil {
			return nil, fmt.Errorf("扫描余额失败: %v", err)
		}

		balance := new(big.Int)
		balance, ok := balance.SetString(balanceStr, 10)
		if !ok {
			continue
		}

		if balance.Cmp(big.NewInt(0)) > 0 {
			balances[address] = balance
		}
	}

	return balances, nil
}

