const hre = require("hardhat");
const fs = require("fs");
const path = require("path");

/**
 * 保存部署地址到文件
 */
function saveDeploymentAddress(contractName, address, networkName, chainId) {
    const deploymentsDir = path.join(__dirname, "..", "deployments");
    const chainDir = path.join(deploymentsDir, `chain-${chainId}`);
    
    // 创建目录
    if (!fs.existsSync(deploymentsDir)) {
        fs.mkdirSync(deploymentsDir, { recursive: true });
    }
    if (!fs.existsSync(chainDir)) {
        fs.mkdirSync(chainDir, { recursive: true });
    }
    
    // 读取或创建 deployed_addresses.json
    const addressesFile = path.join(chainDir, "deployed_addresses.json");
    let addresses = {};
    if (fs.existsSync(addressesFile)) {
        addresses = JSON.parse(fs.readFileSync(addressesFile, "utf8"));
    }
    
    // 保存地址
    addresses[contractName] = address;
    addresses[`${contractName}_network`] = networkName;
    addresses[`${contractName}_chainId`] = chainId.toString();
    addresses[`${contractName}_deployedAt`] = new Date().toISOString();
    
    // 写入文件
    fs.writeFileSync(addressesFile, JSON.stringify(addresses, null, 2));
    console.log(`\n📝 部署地址已保存到: ${addressesFile}`);
}

async function main() {
    console.log("开始部署合约...");

    // 获取网络信息
    const network = await hre.ethers.provider.getNetwork();
    const networkName = hre.network.name;
    const chainId = network.chainId.toString();
    
    console.log(`\n🌐 网络: ${networkName} (Chain ID: ${chainId})`);

    // 获取部署账户
    const [deployer, user1, user2] = await hre.ethers.getSigners();
    console.log("部署账户:", deployer.address);
    console.log("用户1:", user1.address);
    console.log("用户2:", user2.address);

    // 部署合约
    const Token = await hre.ethers.getContractFactory("MintableBurnableToken");
    const token = await Token.deploy(
        "My Token",
        "MTK",
        deployer.address
    );
    await token.waitForDeployment();
    const tokenAddress = await token.getAddress();
    console.log("合约已部署到:", tokenAddress);
    
    // 保存部署地址
    saveDeploymentAddress("MintableBurnableToken", tokenAddress, networkName, chainId);
    
    // 更新后端配置文件
    try {
        const { updateBackendConfig } = require("./updateBackendConfig");
        updateBackendConfig("MintableBurnableToken", chainId);
    } catch (error) {
        console.warn("⚠️  更新后端配置失败:", error.message);
        console.log("💡 可以手动运行: node scripts/updateBackendConfig.js");
    }

    // 获取代币精度
    const decimals = await token.decimals();
    const oneToken = hre.ethers.parseUnits("1", decimals);
    const tenTokens = hre.ethers.parseUnits("10", decimals);
    const fiveTokens = hre.ethers.parseUnits("5", decimals);
    const threeTokens = hre.ethers.parseUnits("3", decimals);

    console.log("\n=== 初始状态 ===");
    const deployerBalance = await token.balanceOf(deployer.address);
    console.log("部署者余额:", hre.ethers.formatUnits(deployerBalance, decimals), "MTK");

    // 1. 铸造代币给 user1
    console.log("\n=== 操作1: 铸造 10 个代币给 user1 ===");
    const mintTx1 = await token.mint(user1.address, tenTokens);
    console.log("交易哈希:", mintTx1.hash);
    await mintTx1.wait();
    console.log("✅ 已铸造 10 MTK 给", user1.address);
    
    // 监听 Transfer 事件（mint 会触发 Transfer 事件）
    const mintReceipt = await mintTx1.wait();
    const transferEvents = mintReceipt.logs
        .filter(log => {
            try {
                const parsed = token.interface.parseLog(log);
                return parsed.name === "Transfer";
            } catch (e) {
                return false;
            }
        })
        .map(log => {
            const parsed = token.interface.parseLog(log);
            return {
                from: parsed.args[0],
                to: parsed.args[1],
                value: parsed.args[2].toString()
            };
        });
    console.log("触发的事件:", transferEvents);

    // 2. 铸造代币给 user2
    console.log("\n=== 操作2: 铸造 5 个代币给 user2 ===");
    const mintTx2 = await token.mint(user2.address, fiveTokens);
    console.log("交易哈希:", mintTx2.hash);
    await mintTx2.wait();
    console.log("✅ 已铸造 5 MTK 给", user2.address);

    // 3. user1 销毁 3 个代币
    console.log("\n=== 操作3: user1 销毁 3 个代币 ===");
    const tokenUser1 = token.connect(user1);
    const burnTx1 = await tokenUser1.burn(threeTokens);
    console.log("交易哈希:", burnTx1.hash);
    await burnTx1.wait();
    console.log("✅ user1 已销毁 3 MTK");
    
    // 监听 Transfer 事件（burn 会触发 Transfer 事件，from 是用户地址，to 是零地址）
    const burnReceipt = await burnTx1.wait();
    const burnEvents = burnReceipt.logs
        .filter(log => {
            try {
                const parsed = token.interface.parseLog(log);
                return parsed.name === "Transfer";
            } catch (e) {
                return false;
            }
        })
        .map(log => {
            const parsed = token.interface.parseLog(log);
            return {
                from: parsed.args[0],
                to: parsed.args[1],
                value: parsed.args[2].toString()
            };
        });
    console.log("触发的事件:", burnEvents);

    // 4. user1 转移 2 个代币给 user2
    console.log("\n=== 操作4: user1 转移 2 个代币给 user2 ===");
    const transferTx = await tokenUser1.transfer(user2.address, hre.ethers.parseUnits("2", decimals));
    console.log("交易哈希:", transferTx.hash);
    await transferTx.wait();
    console.log("✅ user1 已转移 2 MTK 给 user2");
    
    // 监听 Transfer 事件
    const transferReceipt = await transferTx.wait();
    const transferEvents2 = transferReceipt.logs
        .filter(log => {
            try {
                const parsed = token.interface.parseLog(log);
                return parsed.name === "Transfer";
            } catch (e) {
                return false;
            }
        })
        .map(log => {
            const parsed = token.interface.parseLog(log);
            return {
                from: parsed.args[0],
                to: parsed.args[1],
                value: parsed.args[2].toString()
            };
        });
    console.log("触发的事件:", transferEvents2);

    // 5. 部署者销毁 1 个代币
    console.log("\n=== 操作5: 部署者销毁 1 个代币 ===");
    const burnTx2 = await token.burn(oneToken);
    console.log("交易哈希:", burnTx2.hash);
    await burnTx2.wait();
    console.log("✅ 部署者已销毁 1 MTK");

    // 6. user2 转移 1 个代币给部署者
    console.log("\n=== 操作6: user2 转移 1 个代币给部署者 ===");
    const tokenUser2 = token.connect(user2);
    const transferTx2 = await tokenUser2.transfer(deployer.address, oneToken);
    console.log("交易哈希:", transferTx2.hash);
    await transferTx2.wait();
    console.log("✅ user2 已转移 1 MTK 给部署者");

    // 最终余额
    console.log("\n=== 最终余额 ===");
    const finalDeployerBalance = await token.balanceOf(deployer.address);
    const finalUser1Balance = await token.balanceOf(user1.address);
    const finalUser2Balance = await token.balanceOf(user2.address);
    const totalSupply = await token.totalSupply();
    
    console.log("部署者余额:", hre.ethers.formatUnits(finalDeployerBalance, decimals), "MTK");
    console.log("user1 余额:", hre.ethers.formatUnits(finalUser1Balance, decimals), "MTK");
    console.log("user2 余额:", hre.ethers.formatUnits(finalUser2Balance, decimals), "MTK");
    console.log("总供应量:", hre.ethers.formatUnits(totalSupply, decimals), "MTK");

    console.log("\n✅ 所有操作完成！");
}

main()
    .then(() => process.exit(0))
    .catch((error) => {
        console.error(error);
        process.exit(1);
    });

