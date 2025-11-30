# ERC20 追踪系统 - 快速启动指南

## 项目结构

```
hardhat-work/
├── erc20-backend/      # Go 后端服务
├── erc20-contract/     # Solidity 合约
└── erc20-frontend/     # Vue 3 前端应用
```

## 启动步骤

### 1. 启动后端服务

```bash
cd erc20-backend

# 初始化数据库（首次运行）
go run scripts/init_db.go

# 启动后端服务（包含 HTTP API）
go run .
```

后端服务将在 `http://localhost:8080` 启动。

### 2. 启动前端应用

```bash
cd erc20-frontend

# 安装依赖（首次运行）
npm install

# 启动开发服务器
npm run dev
```

前端应用将在 `http://localhost:5173` 启动。

### 3. 访问应用

打开浏览器访问：`http://localhost:5173`
