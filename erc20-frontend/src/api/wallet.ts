import apiClient from './client'

export interface WalletInfoResponse {
  address: string
  eth_balance: string
  token_balance: string
  points: string
}

// 获取钱包完整信息（ETH余额、代币余额、积分）
export const getWalletInfo = async (address: string): Promise<WalletInfoResponse> => {
  return apiClient.get(`/wallet/${address}`)
}

// 保存钱包信息到数据库（查询余额和积分并保存）
export const saveWalletInfo = async (address: string): Promise<WalletInfoResponse & { saved: boolean }> => {
  return apiClient.post(`/wallet/${address}/save`)
}

