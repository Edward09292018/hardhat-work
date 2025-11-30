# ERC20 Mintable & Burnable Token

## 项目结构

```
erc20-contract/
├── contracts/
│   └── MintableBurnableToken.sol  # ERC20 代币合约
├── scripts/
│   ├── deployAndInteract.js       # 部署和交互脚本
│   ├── updateBackendConfig.js    # 更新后端配置脚本
│   └── updateBackendConfig.sh     # 更新后端配置 Shell 脚本
├── test/                           # 测试文件目录
├── hardhat.config.js              # Hardhat 配置文件
└── package.json                    # 项目依赖配置
```

## 使用说明

### 1. 安装依赖

```bash
npm install
```

### 2. 编译合约

```bash
npm run compile
```

### 3. 部署合约

```bash
# 在本地 Hardhat 网络运行
npm run node  # 终端1: 启动本地节点
npm run deploy  # 终端2: 运行部署脚本

# 或在 Hardhat 内置网络运行
npx hardhat run scripts/deployAndInteract.js
```

部署脚本会自动将合约地址更新到后端配置文件 `../erc20-backend/config.json` 中。

### 4. 手动更新后端配置

如果需要手动更新后端配置：

```bash
# 使用 Node.js 脚本
node scripts/updateBackendConfig.js

# 或使用 Shell 脚本
./scripts/updateBackendConfig.sh
```
