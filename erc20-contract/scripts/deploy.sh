#!/bin/bash

# 灵活的部署脚本，支持通过参数或环境变量指定网络
# 用法:
#   ./scripts/deploy.sh                    # 使用默认网络 (hardhat)
#   ./scripts/deploy.sh localhost          # 使用 localhost 网络
#   ./scripts/deploy.sh sepolia            # 使用 sepolia 网络
#   NETWORK=localhost ./scripts/deploy.sh  # 通过环境变量指定网络

NETWORK=${1:-${NETWORK:-hardhat}}

echo "🚀 部署到网络: $NETWORK"
echo ""

if [ "$NETWORK" = "hardhat" ]; then
    npx hardhat run scripts/deployAndInteract.js
else
    npx hardhat run scripts/deployAndInteract.js --network "$NETWORK"
fi

