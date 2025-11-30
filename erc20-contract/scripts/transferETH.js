const { ethers } = require("hardhat");

/**
 * 转账 ETH 到指定地址
 * 用法: npx hardhat run scripts/transferETH.js --network localhost
 * 或: node scripts/transferETH.js <目标地址> <金额(ETH)>
 */
async function main() {
    try {
        // 从命令行参数获取目标地址和金额
        const args = process.argv.slice(2);
        const targetAddress = args[0] || "68ZcJPngNWB4wrBnrxpWfBpK6ndvQRR73QVoH1nGg1a";
        const amountETH = args[1] || "10";
        
        console.log("💰 转账 ETH...");
        console.log(`目标地址: ${targetAddress}`);
        console.log(`转账金额: ${amountETH} ETH`);
        
        // 验证地址格式（以太坊地址应该是0x开头的42字符）
        if (!targetAddress.startsWith("0x") || targetAddress.length !== 42) {
            console.error("\n❌ 错误: 地址格式不正确！");
            console.error("以太坊地址应该是 0x 开头的 42 字符十六进制地址");
            console.error(`当前地址: ${targetAddress}`);
            console.error(`地址长度: ${targetAddress.length}`);
            console.error("\n💡 提示: 您提供的地址看起来像 Solana 地址格式");
            console.error("   如果是以太坊地址，请确保以 0x 开头");
            process.exit(1);
        }
        
        // 连接到网络
        const provider = ethers.provider;
        const network = await provider.getNetwork();
        console.log(`\n🌐 网络: ${network.name} (Chain ID: ${network.chainId})`);
        
        // 获取部署者账户（有大量 ETH）
        const [deployer] = await ethers.getSigners();
        console.log(`📋 发送方地址: ${deployer.address}`);
        
        // 检查账户余额
        const deployerBalance = await provider.getBalance(deployer.address);
        console.log(`发送方余额: ${ethers.formatEther(deployerBalance)} ETH`);
        
        // 检查目标账户当前余额
        const targetBalance = await provider.getBalance(targetAddress);
        console.log(`目标账户当前余额: ${ethers.formatEther(targetBalance)} ETH`);
        
        // 解析转账金额
        const transferAmount = ethers.parseEther(amountETH);
        
        // 检查余额是否足够
        if (deployerBalance < transferAmount) {
            console.error(`\n❌ 错误: 余额不足！`);
            console.error(`需要: ${amountETH} ETH`);
            console.error(`可用: ${ethers.formatEther(deployerBalance)} ETH`);
            process.exit(1);
        }
        
        console.log(`\n📋 转账操作:`);
        console.log(`从: ${deployer.address}`);
        console.log(`到: ${targetAddress}`);
        console.log(`金额: ${amountETH} ETH`);
        
        // 发送交易
        const tx = await deployer.sendTransaction({
            to: targetAddress,
            value: transferAmount,
        });
        
        console.log(`\n⏳ 交易已发送...`);
        console.log(`交易哈希: ${tx.hash}`);
        
        // 等待交易确认
        console.log(`等待交易确认...`);
        const receipt = await tx.wait();
        
        console.log(`\n✅ 交易确认成功！`);
        console.log(`区块号: ${receipt.blockNumber}`);
        console.log(`Gas 使用量: ${receipt.gasUsed.toString()}`);
        console.log(`Gas 价格: ${ethers.formatUnits(receipt.gasPrice || 0n, "gwei")} Gwei`);
        
        // 检查转账后的余额
        const newTargetBalance = await provider.getBalance(targetAddress);
        const newDeployerBalance = await provider.getBalance(deployer.address);
        
        console.log(`\n📋 转账后余额:`);
        console.log(`目标账户余额: ${ethers.formatEther(newTargetBalance)} ETH`);
        console.log(`发送方余额: ${ethers.formatEther(newDeployerBalance)} ETH`);
        
        console.log(`\n✅ 转账完成！`);
    } catch (error) {
        console.error("\n❌ 转账失败:");
        console.error(error.message);
        
        if (error.message.includes("invalid address")) {
            console.error("\n💡 提示: 地址格式无效，请检查地址是否正确");
        } else if (error.message.includes("insufficient funds")) {
            console.error("\n💡 提示: 账户余额不足");
        }
        
        process.exit(1);
    }
}

main()
    .then(() => process.exit(0))
    .catch((error) => {
        console.error(error);
        process.exit(1);
    });

