package utils

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/redis/go-redis/v9"
	"erc20-backend/module"
)

// BloomFilter Redis 布隆过滤器
type BloomFilter struct {
	client    *redis.Client
	key       string
	size      uint    // 预期元素数量
	errorRate float64 // 误判率
	bitSize   uint    // 位数组大小
	hashCount uint    // 哈希函数数量
}

// NewBloomFilter 创建布隆过滤器
func NewBloomFilter(cfg module.RedisConfig) (*BloomFilter, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("连接 Redis 失败: %v", err)
	}

	// 计算位数组大小和哈希函数数量
	bitSize := calculateBitSize(cfg.BloomFilterSize, cfg.BloomFilterErrorRate)
	hashCount := calculateHashCount(cfg.BloomFilterSize, bitSize)

	bf := &BloomFilter{
		client:    client,
		key:       cfg.BloomFilterKey,
		size:      cfg.BloomFilterSize,
		errorRate: cfg.BloomFilterErrorRate,
		bitSize:   bitSize,
		hashCount: hashCount,
	}

	log.Printf("布隆过滤器初始化: key=%s, bitSize=%d, hashCount=%d", bf.key, bitSize, hashCount)

	return bf, nil
}

// calculateBitSize 计算位数组大小
// m = -n*ln(p) / (ln(2)^2)
func calculateBitSize(n uint, p float64) uint {
	if p <= 0 || p >= 1 {
		p = 0.001
	}
	m := float64(n) * (-math.Log(p)) / (math.Log(2) * math.Log(2))
	return uint(math.Ceil(m))
}

// calculateHashCount 计算哈希函数数量
// k = m/n * ln(2)
func calculateHashCount(n uint, m uint) uint {
	if n == 0 {
		return 1
	}
	k := float64(m) / float64(n) * math.Log(2)
	return uint(math.Ceil(k))
}

// Add 添加元素到布隆过滤器
func (bf *BloomFilter) Add(ctx context.Context, item string) error {
	indices := bf.getIndices(item)

	// 使用 Redis BITFIELD 批量设置位
	pipe := bf.client.Pipeline()
	for _, idx := range indices {
		pipe.SetBit(ctx, bf.key, int64(idx), 1)
	}
	_, err := pipe.Exec(ctx)
	return err
}

// Exists 检查元素是否可能存在
func (bf *BloomFilter) Exists(ctx context.Context, item string) (bool, error) {
	indices := bf.getIndices(item)

	// 检查所有位是否都为1
	pipe := bf.client.Pipeline()
	cmds := make([]*redis.IntCmd, len(indices))
	for i, idx := range indices {
		cmds[i] = pipe.GetBit(ctx, bf.key, int64(idx))
	}
	_, err := pipe.Exec(ctx)
	if err != nil {
		return false, err
	}

	// 如果所有位都是1，则可能存在
	for _, cmd := range cmds {
		if cmd.Val() == 0 {
			return false, nil
		}
	}
	return true, nil
}

// getIndices 获取元素的所有哈希索引
func (bf *BloomFilter) getIndices(item string) []uint {
	indices := make([]uint, bf.hashCount)

	// 使用双重哈希：h1 和 h2
	h1, h2 := bf.hash(item)

	for i := uint(0); i < bf.hashCount; i++ {
		// 使用线性组合：h = (h1 + i * h2) % bitSize
		idx := (h1 + i*h2) % bf.bitSize
		indices[i] = idx
	}

	return indices
}

// hash 计算双重哈希值
func (bf *BloomFilter) hash(item string) (uint, uint) {
	// 使用 SHA256 生成哈希
	hash := sha256.Sum256([]byte(item))

	// 取前8字节作为 h1
	h1 := binary.BigEndian.Uint64(hash[0:8])

	// 取接下来8字节作为 h2
	h2 := binary.BigEndian.Uint64(hash[8:16])

	return uint(h1 % uint64(bf.bitSize)), uint(h2 % uint64(bf.bitSize))
}

// CheckAndAdd 检查并添加（如果不存在）
// 返回 true 表示元素已存在（可能是误判），false 表示是新元素
func (bf *BloomFilter) CheckAndAdd(ctx context.Context, item string) (bool, error) {
	exists, err := bf.Exists(ctx, item)
	if err != nil {
		return false, err
	}

	if exists {
		return true, nil // 已存在（可能是误判）
	}

	// 不存在，添加到过滤器
	if err := bf.Add(ctx, item); err != nil {
		return false, err
	}

	return false, nil // 新元素
}

// IsAttack 检查是否是攻击（基于 IP 地址或其他标识）
func (bf *BloomFilter) IsAttack(ctx context.Context, identifier string) (bool, error) {
	// 检查是否在布隆过滤器中
	exists, err := bf.CheckAndAdd(ctx, identifier)
	if err != nil {
		return false, err
	}

	// 如果已存在，可能是攻击
	return exists, nil
}

// Close 关闭 Redis 连接
func (bf *BloomFilter) Close() error {
	return bf.client.Close()
}

// GetStats 获取布隆过滤器统计信息
func (bf *BloomFilter) GetStats(ctx context.Context) (map[string]interface{}, error) {
	// 统计已设置的位数
	bitCount, err := bf.client.BitCount(ctx, bf.key, &redis.BitCount{
		Start: 0,
		End:   int64(bf.bitSize),
	}).Result()
	if err != nil {
		return nil, err
	}

	stats := map[string]interface{}{
		"key":          bf.key,
		"bit_size":     bf.bitSize,
		"hash_count":   bf.hashCount,
		"set_bits":     bitCount,
		"fill_rate":    float64(bitCount) / float64(bf.bitSize),
		"error_rate":   bf.errorRate,
		"expected_size": bf.size,
	}

	return stats, nil
}

