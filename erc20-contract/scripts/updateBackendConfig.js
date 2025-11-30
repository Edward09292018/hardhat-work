const fs = require("fs");
const path = require("path");

/**
 * 更新后端配置文件，将部署的合约地址写入配置
 * @param {string} contractName - 合约名称（如 "MintableBurnableToken"）
 * @param {string} chainId - 链ID
 * @param {string} backendConfigPath - 后端配置文件路径（可选，默认自动查找）
 */
function updateBackendConfig(contractName, chainId, backendConfigPath = null) {
    // 读取部署地址文件
    const deploymentsDir = path.join(__dirname, "..", "deployments");
    const chainDir = path.join(deploymentsDir, `chain-${chainId}`);
    const addressesFile = path.join(chainDir, "deployed_addresses.json");
    
    if (!fs.existsSync(addressesFile)) {
        console.error(`❌ 部署地址文件不存在: ${addressesFile}`);
        return false;
    }
    
    const addresses = JSON.parse(fs.readFileSync(addressesFile, "utf8"));
    const contractAddress = addresses[contractName];
    
    if (!contractAddress) {
        console.error(`❌ 在部署文件中找不到合约地址: ${contractName}`);
        return false;
    }
    
    // 确定后端配置文件路径
    if (!backendConfigPath) {
        // 自动查找后端配置文件
        const backendDir = path.join(__dirname, "..", "..", "erc20-backend");
        backendConfigPath = path.join(backendDir, "config.json");
        
        // 如果不存在，尝试使用 config.json.example
        if (!fs.existsSync(backendConfigPath)) {
            const examplePath = path.join(backendDir, "config.json.example");
            if (fs.existsSync(examplePath)) {
                console.log(`📝 配置文件不存在，从示例文件创建...`);
                fs.copyFileSync(examplePath, backendConfigPath);
            } else {
                console.error(`❌ 找不到后端配置文件: ${backendConfigPath}`);
                return false;
            }
        }
    }
    
    // 读取后端配置
    let backendConfig = {};
    if (fs.existsSync(backendConfigPath)) {
        backendConfig = JSON.parse(fs.readFileSync(backendConfigPath, "utf8"));
    }
    
    // 更新合约地址
    const oldAddress = backendConfig.contract_addr || "未设置";
    backendConfig.contract_addr = contractAddress;
    
    // 可选：更新链ID（如果部署文件中有）
    if (addresses[`${contractName}_chainId`]) {
        const newChainId = parseInt(addresses[`${contractName}_chainId`]);
        if (backendConfig.chain_id !== newChainId) {
            console.log(`📝 更新链ID: ${backendConfig.chain_id} -> ${newChainId}`);
            backendConfig.chain_id = newChainId;
        }
    }
    
    // 可选：更新起始区块（如果配置为0，可以设置为部署时的区块号）
    // 注意：这里不自动更新，因为可能需要手动设置
    
    // 保存配置文件
    fs.writeFileSync(backendConfigPath, JSON.stringify(backendConfig, null, 2));
    
    console.log(`\n✅ 后端配置已更新:`);
    console.log(`   文件: ${backendConfigPath}`);
    console.log(`   合约地址: ${oldAddress} -> ${contractAddress}`);
    if (addresses[`${contractName}_network`]) {
        console.log(`   网络: ${addresses[`${contractName}_network`]}`);
    }
    if (addresses[`${contractName}_chainId`]) {
        console.log(`   链ID: ${addresses[`${contractName}_chainId`]}`);
    }
    
    return true;
}

// 如果直接运行此脚本
if (require.main === module) {
    const args = process.argv.slice(2);
    const contractName = args[0] || "MintableBurnableToken";
    const chainId = args[1] || "1337";
    const backendConfigPath = args[2] || null;
    
    console.log(`\n🔄 更新后端配置...`);
    console.log(`   合约名称: ${contractName}`);
    console.log(`   链ID: ${chainId}`);
    
    const success = updateBackendConfig(contractName, chainId, backendConfigPath);
    process.exit(success ? 0 : 1);
}

module.exports = { updateBackendConfig };

