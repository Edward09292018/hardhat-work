package mapper

import (
	"database/sql"
	"fmt"
	"math/big"
	"time"

	"erc20-backend/module"
)

// BalanceHistoryMapper 余额历史数据映射器（只负责 balance_history 表操作）
type BalanceHistoryMapper struct {
	conn *module.Connection
}

// NewBalanceHistoryMapper 创建余额历史数据映射器
func NewBalanceHistoryMapper(conn *module.Connection) *BalanceHistoryMapper {
	return &BalanceHistoryMapper{conn: conn}
}

// RecordBalanceChange 记录余额变化（只插入到 balance_history 表）
func (m *BalanceHistoryMapper) RecordBalanceChange(address, fromAddr, toAddr, txHash string, blockNumber uint64, amount, balanceBefore, balanceAfter *big.Int, operationType string) error {
	query := `
	INSERT INTO balance_history 
	(address, block_number, transaction_hash, from_address, to_address, amount, operation_type, balance_before, balance_after, created_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := m.conn.DB.Exec(query,
		address,
		blockNumber,
		txHash,
		fromAddr,
		toAddr,
		amount.String(),
		operationType,
		balanceBefore.String(),
		balanceAfter.String(),
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("记录余额变化失败: %v", err)
	}

	return nil
}

// GetBalanceHistory 获取用户余额变动历史
func (m *BalanceHistoryMapper) GetBalanceHistory(address string, limit int) ([]*module.BalanceHistoryRecord, error) {
	query := `
	SELECT address, block_number, transaction_hash, from_address, to_address, 
	       amount, operation_type, balance_before, balance_after, created_at
	FROM balance_history
	WHERE address = ?
	ORDER BY created_at DESC
	LIMIT ?
	`

	rows, err := m.conn.DB.Query(query, address, limit)
	if err != nil {
		return nil, fmt.Errorf("查询余额历史失败: %v", err)
	}
	defer rows.Close()

	var records []*module.BalanceHistoryRecord
	for rows.Next() {
		record := &module.BalanceHistoryRecord{}
		var balanceBeforeStr, balanceAfterStr, amountStr, operationType string
		var createdAt time.Time

		if err := rows.Scan(
			&record.Address,
			&record.BlockNumber,
			&record.TransactionHash,
			&record.FromAddress,
			&record.ToAddress,
			&amountStr,
			&operationType,
			&balanceBeforeStr,
			&balanceAfterStr,
			&createdAt,
		); err != nil {
			return nil, fmt.Errorf("扫描记录失败: %v", err)
		}

		record.Amount = new(big.Int)
		record.Amount.SetString(amountStr, 10)
		record.OperationType = operationType
		record.BalanceBefore = new(big.Int)
		record.BalanceBefore.SetString(balanceBeforeStr, 10)
		record.BalanceAfter = new(big.Int)
		record.BalanceAfter.SetString(balanceAfterStr, 10)
		record.CreatedAt = createdAt

		records = append(records, record)
	}

	return records, nil
}

// GetBalanceHistoryByTimeRange 获取指定时间范围内的余额变化记录（用于积分计算）
func (m *BalanceHistoryMapper) GetBalanceHistoryByTimeRange(address string, startTime, endTime time.Time) ([]*BalanceHistoryItem, error) {
	query := `
	SELECT balance_after, created_at
	FROM balance_history
	WHERE address = ? AND created_at > ? AND created_at <= ?
	ORDER BY created_at ASC
	`

	rows, err := m.conn.DB.Query(query, address, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("查询余额历史失败: %v", err)
	}
	defer rows.Close()

	var items []*BalanceHistoryItem
	for rows.Next() {
		var balanceAfterStr string
		var createdAt time.Time
		if err := rows.Scan(&balanceAfterStr, &createdAt); err != nil {
			continue
		}

		balanceAfter := new(big.Int)
		balanceAfter.SetString(balanceAfterStr, 10)

		items = append(items, &BalanceHistoryItem{
			BalanceAfter: balanceAfter,
			CreatedAt:    createdAt,
		})
	}

	return items, nil
}

// GetLastBalanceBeforeTime 获取指定时间之前的最后一条余额记录
func (m *BalanceHistoryMapper) GetLastBalanceBeforeTime(address string, beforeTime time.Time) (*big.Int, error) {
	query := `
	SELECT balance_after FROM balance_history 
	WHERE address = ? AND created_at <= ?
	ORDER BY created_at DESC 
	LIMIT 1
	`

	var balanceStr string
	err := m.conn.DB.QueryRow(query, address, beforeTime).Scan(&balanceStr)
	if err == sql.ErrNoRows {
		return big.NewInt(0), nil
	}
	if err != nil {
		return nil, fmt.Errorf("查询余额失败: %v", err)
	}

	balance := new(big.Int)
	balance.SetString(balanceStr, 10)
	return balance, nil
}

// BalanceHistoryItem 余额历史项（用于积分计算）
type BalanceHistoryItem struct {
	BalanceAfter *big.Int
	CreatedAt    time.Time
}

