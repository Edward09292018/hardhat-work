import { defineStore } from 'pinia'
import { ref } from 'vue'
import { parseUnits, formatUnits } from 'ethers'
import { getTokenInfo, getTokenBalance, prepareMint, prepareTransfer, prepareBurn, type TokenInfo as APITokenInfo } from '../api/token'
import { useWalletStore } from './wallet'

export interface TokenInfo {
  name: string
  symbol: string
  decimals: number
  totalSupply: string
  balance: string
}

export const useTokenStore = defineStore('token', () => {
  const tokenInfo = ref<TokenInfo | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  // 加载代币信息（从后端API获取）
  const loadTokenInfo = async (): Promise<void> => {
    loading.value = true
    error.value = null

    try {
      const wallet = useWalletStore()
      
      // 从后端获取代币信息
      const apiInfo: APITokenInfo = await getTokenInfo()
      
      // 获取用户余额（如果已连接钱包）
      let balance = '0'
      if (wallet.isConnected && wallet.address) {
        try {
          const balanceResponse = await getTokenBalance(wallet.address)
          balance = balanceResponse.balance
        } catch (err: any) {
          console.warn('获取余额失败:', err)
          // 余额获取失败不影响其他信息显示
        }
      }

      // 转换总供应量和余额为可读格式
      const decimals = apiInfo.decimals
      const totalSupplyFormatted = formatUnits(apiInfo.total_supply, decimals)
      const balanceFormatted = formatUnits(balance, decimals)

      tokenInfo.value = {
        name: apiInfo.name,
        symbol: apiInfo.symbol,
        decimals: decimals,
        totalSupply: totalSupplyFormatted,
        balance: balanceFormatted,
      }
    } catch (err: any) {
      const errorMsg = err.message || err.response?.data?.error || '加载代币信息失败'
      error.value = errorMsg
      console.error('Load token info error:', err)
    } finally {
      loading.value = false
    }
  }

  // 准备 mint 交易（返回交易数据，由前端钱包签名）
  const prepareMintTransaction = async (to: string, amount: string): Promise<{ to: string; data: string }> => {
    loading.value = true
    error.value = null

    try {
      const decimals = tokenInfo.value?.decimals || 18
      const amountWei = parseUnits(amount, decimals).toString()
      
      const txData = await prepareMint(to, amountWei)
      return {
        to: txData.to,
        data: txData.data,
      }
    } catch (err: any) {
      const errorMsg = err.message || err.response?.data?.error || '准备 mint 交易失败'
      error.value = errorMsg
      throw new Error(errorMsg)
    } finally {
      loading.value = false
    }
  }

  // 准备 transfer 交易
  const prepareTransferTransaction = async (to: string, amount: string): Promise<{ to: string; data: string }> => {
    loading.value = true
    error.value = null

    try {
      const decimals = tokenInfo.value?.decimals || 18
      const amountWei = parseUnits(amount, decimals).toString()
      
      const txData = await prepareTransfer(to, amountWei)
      return {
        to: txData.to,
        data: txData.data,
      }
    } catch (err: any) {
      const errorMsg = err.message || err.response?.data?.error || '准备 transfer 交易失败'
      error.value = errorMsg
      throw new Error(errorMsg)
    } finally {
      loading.value = false
    }
  }

  // 准备 burn 交易
  const prepareBurnTransaction = async (amount: string): Promise<{ to: string; data: string }> => {
    loading.value = true
    error.value = null

    try {
      const decimals = tokenInfo.value?.decimals || 18
      const amountWei = parseUnits(amount, decimals).toString()
      
      const txData = await prepareBurn(amountWei)
      return {
        to: txData.to,
        data: txData.data,
      }
    } catch (err: any) {
      const errorMsg = err.message || err.response?.data?.error || '准备 burn 交易失败'
      error.value = errorMsg
      throw new Error(errorMsg)
    } finally {
      loading.value = false
    }
  }

  // 刷新代币信息
  const refreshTokenInfo = async (): Promise<void> => {
    await loadTokenInfo()
  }

  return {
    tokenInfo,
    loading,
    error,
    loadTokenInfo,
    prepareMintTransaction,
    prepareTransferTransaction,
    prepareBurnTransaction,
    refreshTokenInfo,
  }
})
