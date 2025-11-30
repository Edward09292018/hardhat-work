package module

// MySQLConfig MySQL 数据库配置类型定义
// 注意：这是类型定义，实际使用在 config 包中
type MySQLConfig struct {
	Host            string `json:"host"`
	Port            int    `json:"port"`
	User            string `json:"user"`
	Password        string `json:"password"`
	Database        string `json:"database"`
	Charset         string `json:"charset"`
	MaxOpenConns    int    `json:"max_open_conns"`     // 最大打开连接数
	MaxIdleConns    int    `json:"max_idle_conns"`     // 最大空闲连接数
	ConnMaxLifetime int    `json:"conn_max_lifetime"`  // 连接最大生存时间（秒）
	ConnMaxIdleTime int    `json:"conn_max_idle_time"` // 连接最大空闲时间（秒）
	Timeout         int    `json:"timeout"`            // 连接超时时间（秒）
	ReadTimeout     int    `json:"read_timeout"`       // 读取超时时间（秒）
	WriteTimeout    int    `json:"write_timeout"`      // 写入超时时间（秒）
}
