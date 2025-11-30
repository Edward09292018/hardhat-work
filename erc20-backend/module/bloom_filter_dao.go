package module

import "github.com/redis/go-redis/v9"

// BloomFilter Redis 布隆过滤器类型定义
// 注意：这是类型定义，实际实现应该在 filter 包中
type BloomFilter struct {
	Client    *redis.Client
	Key       string
	Size      uint    // 预期元素数量
	ErrorRate float64 // 误判率
	BitSize   uint    // 位数组大小
	HashCount uint    // 哈希函数数量
}
