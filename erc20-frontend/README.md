# ERC20 前端应用

## 项目结构

```
src/
├── api/              # API 接口定义
│   ├── client.ts     # Axios 客户端配置
│   ├── balance.ts    # 余额相关 API
│   ├── points.ts     # 积分相关 API
│   └── health.ts     # 健康检查 API
├── components/       # Vue 组件
├── router/          # 路由配置
├── stores/          # Pinia 状态管理
├── utils/           # 工具函数
│   └── format.ts    # 格式化工具
├── views/           # 页面视图
│   ├── DashboardView.vue      # 仪表板
│   └── BalanceDetailView.vue  # 余额详情
├── App.vue          # 根组件
└── main.ts          # 入口文件
```

## 使用说明

### 1. 安装依赖

```bash
npm install
```

### 2. 配置环境变量

复制 `.env.example` 为 `.env` 并修改 API 地址（如果需要）：

```bash
cp .env.example .env
```

编辑 `.env` 文件：

```env
VITE_API_BASE_URL=http://localhost:8080/api/v1
```

### 3. 启动开发服务器

```bash
npm run dev
```

应用将在 `http://localhost:5173` 启动。

### 4. 构建生产版本

```bash
npm run build
```

构建产物将输出到 `dist` 目录。
