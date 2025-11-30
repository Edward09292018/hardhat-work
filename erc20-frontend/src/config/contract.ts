import apiClient from '../api/client'

// 配置缓存
let CONFIG_CACHE: { contract_addr: string; chain_id: number; rpc_url: string } | null = null

// 从后端获取配置（合约地址只从后端获取，不硬编码）
export async function getConfig() {
  if (CONFIG_CACHE) {
    return CONFIG_CACHE
  }

  try {
    const response = await apiClient.get('/config')
    CONFIG_CACHE = {
      contract_addr: response.contract_addr,
      chain_id: parseInt(response.chain_id),
      rpc_url: response.rpc_url,
    }
    return CONFIG_CACHE
  } catch (error) {
    console.error('从后端获取配置失败:', error)
    throw new Error('无法获取后端配置，请确保后端服务正在运行')
  }
}

// 清除配置缓存（用于重新获取）
export function clearConfigCache() {
  CONFIG_CACHE = null
}

