package module

// RedisConfig Redis 配置类型定义
// 注意：这是类型定义，实际使用在 config 包中
type RedisConfig struct {
	Host                string  `json:"host"`
	Port                int     `json:"port"`
	Password            string  `json:"password"`
	DB                  int     `json:"db"`
	BloomFilterKey      string  `json:"bloom_filter_key"`        // 布隆过滤器 key
	BloomFilterSize     uint    `json:"bloom_filter_size"`       // 布隆过滤器大小（预期元素数量）
	BloomFilterErrorRate float64 `json:"bloom_filter_error_rate"` // 误判率
}

