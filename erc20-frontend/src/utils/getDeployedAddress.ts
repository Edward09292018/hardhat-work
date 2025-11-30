/**
 * 从部署文件中获取最新的合约地址
 * 注意：这个功能需要能够访问部署文件，在生产环境中可能需要通过 API 获取
 */

export async function getLatestDeployedAddress(): Promise<string | null> {
  try {
    // 尝试从部署文件读取（仅在开发环境）
    if (import.meta.env.DEV) {
      // 这里可以添加逻辑从部署文件读取
      // 或者通过 API 从后端获取
    }
    return null
  } catch (err) {
    console.error('获取部署地址失败:', err)
    return null
  }
}

/**
 * 验证合约地址是否存在
 */
export async function verifyContractAddress(
  address: string,
  rpcUrl: string = 'http://127.0.0.1:8545'
): Promise<boolean> {
  try {
    const response = await fetch(rpcUrl, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        jsonrpc: '2.0',
        method: 'eth_getCode',
        params: [address, 'latest'],
        id: 1,
      }),
    })

    const data = await response.json()
    const code = data.result || '0x'
    return code !== '0x' && code !== '0x0'
  } catch (err) {
    console.error('验证合约地址失败:', err)
    return false
  }
}

