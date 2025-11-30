#!/bin/bash

# 更新后端配置文件的便捷脚本
# 用法:
#   ./scripts/updateBackendConfig.sh                    # 使用默认值 (MintableBurnableToken, chain-1337)
#   ./scripts/updateBackendConfig.sh MintableBurnableToken 1337
#   ./scripts/updateBackendConfig.sh MintableBurnableToken 1337 /path/to/config.json

CONTRACT_NAME=${1:-MintableBurnableToken}
CHAIN_ID=${2:-1337}
CONFIG_PATH=${3:-}

echo "🔄 更新后端配置..."
echo "   合约名称: $CONTRACT_NAME"
echo "   链ID: $CHAIN_ID"

if [ -n "$CONFIG_PATH" ]; then
    node scripts/updateBackendConfig.js "$CONTRACT_NAME" "$CHAIN_ID" "$CONFIG_PATH"
else
    node scripts/updateBackendConfig.js "$CONTRACT_NAME" "$CHAIN_ID"
fi

