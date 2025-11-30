# 部署使用说明

## 🚀 部署命令（已优化，无需 `-- --`）

### 方式1: 使用 npm 脚本（推荐）

```bash
# 使用默认网络 (hardhat 内置临时网络)
npm run deploy

# 部署到 localhost 网络（简洁！）
npm run deploy:localhost

# 部署到其他网络，使用环境变量
HARDHAT_NETWORK=sepolia npm run deploy
```

### 方式2: 直接使用 hardhat 命令

```bash
# 默认网络
npx hardhat run scripts/deployAndInteract.js

# 指定网络
npx hardhat run scripts/deployAndInteract.js --network localhost
npx hardhat run scripts/deployAndInteract.js --network sepolia
```

## 📝 查看部署地址

部署完成后，地址会自动保存到：

```
deployments/chain-<链ID>/deployed_addresses.json
```

例如：
- Hardhat 网络: `deployments/chain-31337/deployed_addresses.json`
- Localhost: `deployments/chain-1337/deployed_addresses.json`
- Sepolia: `deployments/chain-11155111/deployed_addresses.json`

### 文件格式示例

```json
{
  "MintableBurnableToken": "0x5FbDB2315678afecb367f032d93F642f64180aa3",
  "MintableBurnableToken_network": "localhost",
  "MintableBurnableToken_chainId": "1337",
  "MintableBurnableToken_deployedAt": "2024-01-01T12:00:00.000Z"
}
```

## 💡 使用示例

### 快速测试（临时网络）

```bash
npm run deploy
```

### 持久化部署（localhost）

```bash
# 终端1: 启动本地节点
npm run node

# 终端2: 部署
npm run deploy:localhost
```

### 部署到测试网

```bash
# 确保 hardhat.config.js 中已配置对应网络
HARDHAT_NETWORK=sepolia npm run deploy
```

