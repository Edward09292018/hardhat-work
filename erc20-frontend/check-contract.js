#!/usr/bin/env node

/**
 * 快速检查合约是否存在
 * 使用方法: node check-contract.js [合约地址]
 */

const CONTRACT_ADDRESS = process.argv[2] || '0xDc64a140Aa3E981100a9becA4E685f962f0cF6C9'
const RPC_URL = process.argv[3] || 'http://127.0.0.1:8545'

async function checkContract() {
  console.log('🔍 检查合约状态...\n')
  console.log(`合约地址: ${CONTRACT_ADDRESS}`)
  console.log(`RPC URL: ${RPC_URL}\n`)

  try {
    // 检查 RPC 连接
    console.log('1. 检查 RPC 连接...')
    const blockResponse = await fetch(RPC_URL, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        jsonrpc: '2.0',
        method: 'eth_blockNumber',
        params: [],
        id: 1,
      }),
    })
    const blockData = await blockResponse.json()
    if (blockData.error) {
      console.error('❌ RPC 连接失败:', blockData.error)
      return
    }
    const blockNumber = parseInt(blockData.result, 16)
    console.log(`✅ RPC 连接成功，当前区块: ${blockNumber}\n`)

    // 检查合约代码
    console.log('2. 检查合约代码...')
    const codeResponse = await fetch(RPC_URL, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        jsonrpc: '2.0',
        method: 'eth_getCode',
        params: [CONTRACT_ADDRESS, 'latest'],
        id: 1,
      }),
    })
    const codeData = await codeResponse.json()
    if (codeData.error) {
      console.error('❌ 查询合约代码失败:', codeData.error)
      return
    }
    const code = codeData.result
    if (code === '0x' || code === '0x0') {
      console.log('❌ 合约不存在！')
      console.log('\n💡 解决方案:')
      console.log('   运行以下命令重新部署合约:')
      console.log('   cd erc20-contract')
      console.log('   npx hardhat run scripts/deployAndInteract.js --network localhost')
    } else {
      console.log(`✅ 合约存在！代码长度: ${code.length} 字符`)
      console.log(`   代码预览: ${code.substring(0, 50)}...`)
    }
  } catch (error) {
    console.error('❌ 检查失败:', error.message)
    console.log('\n💡 可能的原因:')
    console.log('   1. Hardhat 节点未运行')
    console.log('   2. RPC URL 不正确')
    console.log('   3. 网络连接问题')
  }
}

checkContract()

