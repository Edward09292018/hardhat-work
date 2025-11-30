# 更新后端配置脚本说明

## 使用方法

### 方法1: 自动更新（推荐）

部署脚本 `deployAndInteract.js` 已经集成了自动更新功能。当你运行部署脚本时，会自动更新后端配置：

```bash
npx hardhat run scripts/deployAndInteract.js
# 或
./scripts/deploy.sh
```

### 方法2: 手动运行 Node.js 脚本

```bash
# 使用默认值（MintableBurnableToken, chain-1337）
node scripts/updateBackendConfig.js

# 指定合约名称和链ID
node scripts/updateBackendConfig.js MintableBurnableToken 1337

# 指定合约名称、链ID和配置文件路径
node scripts/updateBackendConfig.js MintableBurnableToken 1337 ../erc20-backend/config.json
```

### 方法3: 使用 Shell 脚本

```bash
# 使用默认值
./scripts/updateBackendConfig.sh

# 指定合约名称和链ID
./scripts/updateBackendConfig.sh MintableBurnableToken 1337

# 指定所有参数
./scripts/updateBackendConfig.sh MintableBurnableToken 1337 /path/to/config.json
```
