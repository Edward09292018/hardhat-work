import apiClient from './client'

export interface TokenInfo {
  name: string
  symbol: string
  decimals: number
  total_supply: string
  contract_addr: string
}

export interface PrepareTransactionResponse {
  to: string
  data: string
  block_number: number
  function: string
}

// 获取代币信息
export const getTokenInfo = async (): Promise<TokenInfo> => {
  return apiClient.get('/token/info')
}

// 获取地址的代币余额
export const getTokenBalance = async (address: string): Promise<{ address: string; balance: string }> => {
  return apiClient.get(`/token/balance/${address}`)
}

// 准备 mint 交易
export const prepareMint = async (to: string, amount: string): Promise<PrepareTransactionResponse> => {
  return apiClient.post('/token/prepare/mint', { to, amount })
}

// 准备 transfer 交易
export const prepareTransfer = async (to: string, amount: string): Promise<PrepareTransactionResponse> => {
  return apiClient.post('/token/prepare/transfer', { to, amount })
}

// 准备 burn 交易
export const prepareBurn = async (amount: string): Promise<PrepareTransactionResponse> => {
  return apiClient.post('/token/prepare/burn', { amount })
}

// 获取合约所有者地址
export const getTokenOwner = async (): Promise<{ owner: string }> => {
  return apiClient.get('/token/owner')
}

