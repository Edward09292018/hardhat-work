# ERC20 事件追踪服务

## 项目结构

```
erc20-backend/
├── main.go                    # 主程序入口
├── module/                     # 所有类型定义（统一 _dao.go 后缀）
│   ├── balance_record_dao.go
│   ├── balance_service_dao.go
│   ├── bloom_filter_dao.go
│   ├── config_dao.go
│   ├── connection_dao.go
│   ├── mysql_config_dao.go
│   ├── points_service_dao.go
│   ├── pool_stats_dao.go
│   ├── redis_config_dao.go
│   └── tracker_service_dao.go
├── utils/                      # 工具层（数据库连接、配置加载、布隆过滤器等）
│   ├── connection.go           # 数据库连接管理
│   ├── loading.go              # 配置文件加载
│   └── bloom_filter.go         # Redis 布隆过滤器
├── mapper/                     # 数据映射层（只负责数据库操作，一张表一个 mapper）
│   ├── user_balance_mapper.go      # user_balances 表操作
│   ├── balance_history_mapper.go   # balance_history 表操作
│   ├── user_points_mapper.go        # user_points 表操作
│   └── points_history_mapper.go    # points_history 表操作
├── service/                    # 服务层（包含业务逻辑）
│   ├── balance_service.go
│   ├── points_service.go
│   └── tracker_service.go
├── controller/                 # 控制器层
│   ├── balance_controller.go
│   ├── points_controller.go
│   └── tracker_controller.go
├── api/                        # API 路由层
│   └── router.go
├── schedule/                   # 定时任务
│   └── tasks.go
├── server/                     # 服务器启动
│   └── server.go
├── scripts/                    # 脚本
│   ├── init_db.go              # 数据库初始化脚本
│   ├── migrate_add_operation_type.go  # 数据库迁移脚本
│   └── migrate_add_operation_type.sql # 数据库迁移 SQL
├── go.mod                      # Go 模块依赖
├── go.sum                      # Go 依赖校验
├── config.json.example         # 配置文件示例
├── config.json                 # 配置文件（需要创建）
├── SCHEDULE_README.md          # 定时任务说明文档
└── README.md                   # 说明文档
```

## 使用说明

### 1. 安装依赖

```bash
go mod download
```

### 2. 创建配置文件

```bash
cp config.json.example config.json
```

编辑 `config.json`，配置 RPC URL、合约地址、MySQL 和 Redis 连接信息。

### 3. 初始化数据库

```bash
go run scripts/init_db.go
```

### 4. 启动服务

```bash
# 完整模式（重建历史余额 + 监听新事件）
go run .

# 仅重建历史余额（不监听新事件）
go run . -rebuild-only

# 指定配置文件
go run . -config=my-config.json
```

### 5. 命令行参数

- `-config`: 配置文件路径（默认: `config.json`）
- `-rebuild-only`: 仅重建历史余额，不监听新事件
