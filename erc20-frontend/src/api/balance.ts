import apiClient from './client'

export interface BalanceResponse {
  address: string
  balance: string
}

export interface AllBalancesResponse {
  balances: Record<string, string>
}

export interface BalanceHistoryItem {
  address: string
  block_number: number
  transaction_hash: string
  from_address: string
  to_address: string
  amount: string
  operation_type: string // mint/burn/transfer
  balance_before: string
  balance_after: string
  created_at: string
}

export interface BalanceHistoryResponse {
  address: string
  limit: number
  count: number
  history: BalanceHistoryItem[]
}

// 获取单个地址余额
export const getBalance = async (address: string): Promise<BalanceResponse> => {
  return apiClient.get(`/balance/${address}`)
}

// 获取所有余额
export const getAllBalances = async (): Promise<AllBalancesResponse> => {
  return apiClient.get('/balance/all')
}

// 获取余额历史
export const getBalanceHistory = async (
  address: string,
  limit: number = 100
): Promise<BalanceHistoryResponse> => {
  return apiClient.get(`/balance/history/${address}`, {
    params: { limit },
  })
}

